package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"ownblog/global"
	"ownblog/utils"
)

const captchaTTL = 120 * time.Second

// CaptchaCreate 处理 POST /api/v1/captcha/create。
// 答案只写 Redis，响应体只带 captchaId 与图片，绝不带答案。
func CaptchaCreate(c *gin.Context) {
	if global.RDB == nil {
		// Redis 不可用时不能发验证码：答案存不住，等于没有防线
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "注册服务暂时不可用，请稍后再试"})
		return
	}

	text, imageBase64, err := utils.NewCaptcha()
	if err != nil {
		global.LOG.Error("生成验证码失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
		return
	}

	id := uuid.NewString()
	if err := global.RDB.Set(c.Request.Context(), "captcha:"+id, text, captchaTTL).Err(); err != nil {
		global.LOG.Warn("写入验证码失败", zap.Error(err))
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "注册服务暂时不可用，请稍后再试"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"captchaId":   id,
		"imageBase64": imageBase64,
		"expiresIn":   int(captchaTTL.Seconds()),
	})
}
