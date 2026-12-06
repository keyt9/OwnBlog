package controllers

import (
	"net/http"
	"strconv"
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
	u, err := models.FindUserByAccount(ctx, req.Account)
	if err != nil {
		status, msg := utils.ErrorStatus(err)
		c.JSON(status, gin.H{"error": msg})
		return
	}
	// 账号不存在与密码错误返回同一句话，避免枚举
	if !utils.CheckPassword(u.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号或密码错误"})
		return
	}
	if u.Status == 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "账号已被禁用"})
		return
	}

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
