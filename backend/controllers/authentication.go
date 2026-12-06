package controllers

import (
	"net/http"

	"time"

	"github.com/gin-gonic/gin"

	"ownblog/global"
	"ownblog/models"
	"ownblog/utils"
)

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
