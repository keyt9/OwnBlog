package middlewares

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"ownblog/global"
	"ownblog/models"
	"ownblog/utils"
)

// securityPolicy 对应 settings.key = 'security_policy' 的 JSON。
// 阈值放这里而不是写死，是为了被刷时能立刻调低，不用重启服务。
type securityPolicy struct {
	GlobalIPPerMin  int      `json:"globalIpPerMin"`
	IPWhitelist     []string `json:"ipWhitelist"`
	RegisterPerHour int      `json:"registerPerHour"`
	RegisterPerDay  int      `json:"registerPerDay"`
}

func defaultPolicy() securityPolicy {
	return securityPolicy{
		GlobalIPPerMin:  300,
		IPWhitelist:     []string{"127.0.0.1", "::1", "::ffff:127.0.0.1"},
		RegisterPerHour: 3,
		RegisterPerDay:  10,
	}
}

var (
	policyMu    sync.RWMutex
	policyCache securityPolicy
	policyAt    time.Time
)

// currentPolicy 读 settings 里的风控阈值，缓存 30 秒。
// 读失败或字段缺失时回落到内置默认值，绝不让限流因为配置坏了而失效。
func currentPolicy(ctx context.Context) securityPolicy {
	policyMu.RLock()
	cached, at := policyCache, policyAt
	policyMu.RUnlock()
	if !at.IsZero() && time.Since(at) < 30*time.Second {
		return cached
	}

	p := defaultPolicy()
	if raw := models.GetSetting(ctx, "security_policy"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			if global.LOG != nil {
				global.LOG.Warn("security_policy 解析失败，使用默认阈值", zap.Error(err))
			}
			p = defaultPolicy()
		}
	}
	if p.GlobalIPPerMin <= 0 {
		p.GlobalIPPerMin = defaultPolicy().GlobalIPPerMin
	}
	if len(p.IPWhitelist) == 0 {
		p.IPWhitelist = defaultPolicy().IPWhitelist
	}
	if p.RegisterPerHour <= 0 {
		p.RegisterPerHour = defaultPolicy().RegisterPerHour
	}
	if p.RegisterPerDay <= 0 {
		p.RegisterPerDay = defaultPolicy().RegisterPerDay
	}

	policyMu.Lock()
	policyCache, policyAt = p, time.Now()
	policyMu.Unlock()
	return p
}

// LimitRule 是一条路由的限流策略。
type LimitRule struct {
	Bucket int           // 桶容量（允许的突发次数）
	Per    time.Duration // 回满窗口
	ByUser bool          // true 按登录用户计数，否则按 IP
}

// GlobalLimit 单 IP 全站限流，挂在 CORS 之后、认证之前。
// 未认证的洪水要最先挡掉，省掉后面的 bcrypt 与 DB。
func GlobalLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := utils.RealClientIP(c)
		p := currentPolicy(c.Request.Context())
		if utils.IsWhitelisted(ip, p.IPWhitelist) {
			c.Next()
			return
		}

		key := "rate:ip:" + utils.LimitKey(ip)
		if ok, wait := utils.TakeToken(c.Request.Context(), key, p.GlobalIPPerMin, time.Minute, 1); !ok {
			abortTooMany(c, wait, "请求过于频繁，请稍后再试")
			return
		}
		c.Next()
	}
}

// RouteLimit 按路由模板限流。规则集中在调用方传入的表里，
// 不在 handler 里写 if——加限流只改配置，不改业务代码。
func RouteLimit(rules map[string]LimitRule) gin.HandlerFunc {
	return func(c *gin.Context) {
		route := c.FullPath()
		rule, hit := rules[route]
		if !hit || rule.Bucket <= 0 {
			c.Next()
			return
		}

		ip := utils.RealClientIP(c)
		p := currentPolicy(c.Request.Context())
		if utils.IsWhitelisted(ip, p.IPWhitelist) {
			c.Next()
			return
		}

		var key string
		if rule.ByUser {
			userID := utils.UserID(c)
			// 未登录时 UserID 为 0：交给 GlobalLimit 兜底，不在这里重复计
			if userID <= 0 {
				c.Next()
				return
			}
			key = "rate:route:" + route + ":user:" + strconv.FormatInt(userID, 10)
		} else {
			key = "rate:route:" + route + ":ip:" + utils.LimitKey(ip)
		}

		if ok, wait := utils.TakeToken(c.Request.Context(), key, rule.Bucket, rule.Per, 1); !ok {
			abortTooMany(c, wait, "操作过于频繁，请稍后再试")
			return
		}
		c.Next()
	}
}

// UserLimit 登录用户行为限流（L3）。
// 挂在认证之后，因为要拿 uid；未登录直接放行，由 GlobalLimit 负责。
func UserLimit(writesPerMin, readsPerMin int) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := utils.UserID(c)
		if userID <= 0 {
			c.Next()
			return
		}

		limit := readsPerMin
		if isWriteAction(c.Request.URL.Path) {
			limit = writesPerMin
		}
		key := "rate:user:" + strconv.FormatInt(userID, 10)
		if ok, wait := utils.TakeToken(c.Request.Context(), key, limit, time.Minute, 1); !ok {
			abortTooMany(c, wait, "操作过于频繁，请稍后再试")
			return
		}
		c.Next()
	}
}

// isWriteAction 判断动作是否属于写操作。全站 POST，「动作」看路径最后一段。
func isWriteAction(path string) bool {
	return strings.Contains(path, "/create") ||
		strings.Contains(path, "/update") ||
		strings.Contains(path, "/delete") ||
		strings.Contains(path, "/like") ||
		strings.Contains(path, "/publish") ||
		strings.Contains(path, "/archive")
}

// abortTooMany 统一 429 响应：必须带 Retry-After，前端据此置灰按钮，
// 而不是让用户盲目刷新。
func abortTooMany(c *gin.Context, waitSec int, message string) {
	if waitSec < 1 {
		waitSec = 1
	}
	c.Header("Retry-After", strconv.Itoa(waitSec))
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": message})
}
