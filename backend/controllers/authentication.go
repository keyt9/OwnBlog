package controllers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"ownblog/global"
	"ownblog/models"
	"ownblog/utils"
)

// Register 处理 POST /api/v1/users/create。
// 验证码前置：没通过验证码不做任何 DB 写入，脚本也就灌不进来。
func Register(c *gin.Context) {
	ctx := c.Request.Context()

	if !models.RegisterAllowed(ctx) {
		c.JSON(http.StatusForbidden, gin.H{"error": "本站暂未开放注册"})
		return
	}

	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if msg := req.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	// 验证码校验：GETDEL 一次性，错一次就失效，同一个 id 不能重试
	if !utils.VerifyCaptcha(ctx, req.CaptchaID, req.CaptchaAnswer) {
		utils.AuditLog(c, "user.register.blocked", "user", 0, map[string]string{"reason": "captcha"})
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "验证码已失效，请重新获取"})
		return
	}

	// 同 IP 每日上限；小时限制由路由级限流负责
	ip := utils.RealClientIP(c)
	dayKey := "rate:day:register:" + utils.LimitKey(ip)
	if ok, wait := utils.AllowFixedWindow(ctx, dayKey, models.RegisterPerDay(ctx), 24*time.Hour); !ok {
		utils.AuditLog(c, "user.register.blocked", "user", 0, map[string]string{"reason": "ip_day_limit"})
		c.Header("Retry-After", strconv.Itoa(wait))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "今日注册次数已达上限，请明天再试"})
		return
	}

	u, err := models.CreateUser(ctx, &req)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		utils.AuditLog(c, "user.register.blocked", "user", 0, map[string]string{"reason": msg})
		c.JSON(status, gin.H{"error": msg})
		return
	}

	perms, err := models.PermissionsOf(ctx, u.ID)
	if err != nil {
		perms = []string{}
	}

	utils.AuditLog(c, "user.register", "user", u.ID, nil)
	// 不签发 token：注册成功后前端跳登录页
	c.JSON(http.StatusCreated, gin.H{"user": u.ToPublic(), "permissions": perms})
}

// SessionCreate 处理 POST /api/v1/sessions/create（登录）。
// 注意 bcrypt 单次约 250ms，这个接口必须在路由层挂限流，否则就是 CPU 放大器。
func SessionCreate(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求体不是合法 JSON"})
		return
	}
	if msg := req.Validate(); msg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}

	ctx := c.Request.Context()

	// 锁定期内即使密码正确也不放行：否则爆破只要蒙对一次就成功
	if utils.LoginLocked(ctx, req.Account) {
		c.Header("Retry-After", strconv.Itoa(loginLockSeconds))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "尝试次数过多，请 15 分钟后再试"})
		return
	}

	u, err := models.FindUserByAccount(ctx, req.Account)
	if err != nil {
		rejectLogin(c, req.Account, err)
		return
	}
	// 账号不存在与密码错误返回同一句话，避免枚举
	if !utils.CheckPassword(u.PasswordHash, req.Password) {
		rejectLogin(c, req.Account, nil)
		return
	}
	if u.Status == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "账号已被禁用"})
		return
	}

	utils.ClearLoginFailure(ctx, req.Account)

	accessTTL := time.Duration(global.CONF.JWT.AccessTTLMin) * time.Minute
	refreshTTL := time.Duration(global.CONF.JWT.RefreshTTLDay) * 24 * time.Hour

	access, err := utils.Sign(u.ID, "access", global.CONF.JWT.AccessSecret, accessTTL, global.CONF.JWT.Issuer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}
	refresh, err := utils.Sign(u.ID, "refresh", global.CONF.JWT.RefreshSecret, refreshTTL, global.CONF.JWT.Issuer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}

	perms, err := models.PermissionsOf(ctx, u.ID)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	models.TouchLogin(ctx, u.ID)

	c.JSON(http.StatusCreated, models.TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int(accessTTL.Seconds()),
		User:         u.ToPublic(),
		Permissions:  perms,
	})
}

// loginLockSeconds 与 utils 里的锁定窗口保持一致，用于 Retry-After。
const loginLockSeconds = 900

// rejectLogin 统一处理登录失败：先判内部错误，再记失败次数，达到上限就锁。
// 账号不存在与密码错误返回同一句话，避免枚举账号。
func rejectLogin(c *gin.Context, account string, cause error) {
	if cause != nil {
		if status, msg := utils.ErrorStatus(cause); status >= http.StatusInternalServerError {
			c.JSON(status, gin.H{"error": msg})
			return
		}
	}

	if locked, wait := utils.RecordLoginFailure(c.Request.Context(), account); locked {
		c.Header("Retry-After", strconv.Itoa(wait))
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "尝试次数过多，请 15 分钟后再试"})
		return
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
}

// RefreshToken 处理 POST /api/v1/sessions/refresh。
// v1 不轮换：只换 access，refresh 在 7 天内固定复用，无状态、无黑名单、并发刷新不会误杀。
func RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 refreshToken"})
		return
	}

	claims, err := utils.Parse(req.RefreshToken, global.CONF.JWT.RefreshSecret, "refresh", global.CONF.JWT.Issuer)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "登录状态已失效，请重新登录"})
		return
	}

	ctx := c.Request.Context()
	var u models.User
	if err := global.DB.WithContext(ctx).First(&u, claims.UserID).Error; err != nil || u.Status != 1 {
		// 用户被禁用或已删除时，未过期的 refresh 也不能用
		c.JSON(http.StatusUnauthorized, gin.H{"error": "登录状态已失效，请重新登录"})
		return
	}

	accessTTL := time.Duration(global.CONF.JWT.AccessTTLMin) * time.Minute
	access, err := utils.Sign(u.ID, "access", global.CONF.JWT.AccessSecret, accessTTL, global.CONF.JWT.Issuer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken": access,
		"expiresIn":   int(accessTTL.Seconds()),
	})
}

// Profile 处理 POST /api/v1/users/profile（当前用户信息）。
func Profile(c *gin.Context) {
	ctx := c.Request.Context()
	userID := utils.UserID(c)

	var u models.User
	if err := global.DB.WithContext(ctx).First(&u, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	perms, err := models.PermissionsOf(ctx, userID)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u.ToPublic(), "permissions": perms})
}
