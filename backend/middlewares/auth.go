package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"ownblog/global"
	"ownblog/models"
	"ownblog/utils"
)

// CORS 只用于 curl / Postman 这类直连调试。
// 开发与测试环境前端走 Vite 代理，浏览器看到的是同源，压根不触发预检。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && isAllowedOrigin(origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key, X-Trace-Id")
			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			c.Header("Access-Control-Expose-Headers", "X-Trace-Id, Location, Idempotency-Replayed")
			c.Header("Access-Control-Max-Age", "600")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// isAllowedOrigin 生产必须收敛到自己的域名，dev 放行本机端口。
func isAllowedOrigin(origin string) bool {
	if global.CONF.App.Env != "prod" {
		return strings.HasPrefix(origin, "http://localhost:") ||
			strings.HasPrefix(origin, "http://127.0.0.1:")
	}
	allowed := []string{"https://ownblog.dev", "https://www.ownblog.dev"}
	for _, a := range allowed {
		if origin == a {
			return true
		}
	}
	return false
}

// OptionalAuth 有 token 就解析，没有也放行。用于"登录后多返回 liked"这类接口。
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, ok := parseUID(c)
		if ok {
			c.Set(utils.UIDKey, uid)
			c.Request = c.Request.WithContext(models.WithAuditUID(c.Request.Context(), uid))
		}
		c.Next()
	}
}

// MustAuth 要求登录，失败直接 401。
func MustAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, ok := parseUID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		c.Set(utils.UIDKey, uid)
		// 把操作人写进 request context，model 层的 BeforeCreate/Update hook 靠它自动填 created_by/updated_by。
		c.Request = c.Request.WithContext(models.WithAuditUID(c.Request.Context(), uid))
		c.Next()
	}
}

// RequirePerm 校验权限码。必须在 MustAuth 之后。
func RequirePerm(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := utils.UID(c)
		if uid == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "请先登录"})
			return
		}
		if !models.HasPerm(c.Request.Context(), uid, code) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "缺少权限：" + code})
			return
		}
		c.Next()
	}
}

// parseUID 从 Authorization 头解析 access token。
func parseUID(c *gin.Context) (int64, bool) {
	token := utils.BearerToken(c.GetHeader("Authorization"))
	if token == "" {
		return 0, false
	}
	claims, err := utils.Parse(token, global.CONF.JWT.AccessSecret, "access", global.CONF.JWT.Issuer)
	if err != nil {
		return 0, false
	}
	return claims.UID, true
}
