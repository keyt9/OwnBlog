package middlewares

import (
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"ownblog/global"
	"ownblog/utils"
)

// Recovery 兜住 panic。返回 500 + 通用文案，绝不把堆栈吐给前端。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				global.LOG.Error("panic recovered",
					zap.Any("panic", r),
					zap.String("path", c.Request.URL.Path),
					zap.String("trace_id", c.GetString(utils.TraceKey)),
					zap.ByteString("stack", debug.Stack()),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "服务暂时不可用"})
			}
		}()
		c.Next()
	}
}

// RequestID 生成或透传 trace id，写进 context 和响应头。
// 排查问题时靠它把一次请求的日志串起来。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		tid := c.GetHeader("X-Trace-Id")
		if tid == "" || len(tid) > 64 {
			tid = uuid.NewString()[:26]
		}
		c.Set(utils.TraceKey, tid)
		c.Header("X-Trace-Id", tid)
		c.Next()
	}
}

// AccessLog 记录结构化访问日志，供监控中间件与排障共用。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		cost := time.Since(start)

		// 静态与探针不记，日志会被刷没
		path := c.Request.URL.Path
		if path == "/healthz" || path == "/readyz" {
			return
		}

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("cost", cost),
			zap.String("ip", c.ClientIP()),
			zap.String("trace_id", c.GetString(utils.TraceKey)),
		}
		if userID := utils.UserID(c); userID > 0 {
			fields = append(fields, zap.Int64("uid", userID))
		}

		switch {
		case c.Writer.Status() >= http.StatusInternalServerError:
			global.LOG.Error("request", fields...)
		case cost > 500*time.Millisecond:
			global.LOG.Warn("slow request", fields...)
		default:
			global.LOG.Info("request", fields...)
		}
	}
}
