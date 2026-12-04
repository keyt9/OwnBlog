package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ownblog/global"
)

// Health 存活探针：只证明进程还活着，不查依赖。
// 查依赖会让"数据库抖一下"被上游判定为"进程挂了"，重启反而更糟。
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"uptime": time.Since(startAt).Round(time.Second).String(),
	})
}

// Ready 就绪探针：查依赖。依赖不可用时返回 503，让流量不要打进来。
func Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	type dep struct {
		Name   string `json:"name"`
		OK     bool   `json:"ok"`
		Detail string `json:"detail,omitempty"`
	}
	deps := make([]dep, 0, 3)
	allOK := true

	if sqlDB, err := global.DB.DB(); err != nil {
		allOK = false
		deps = append(deps, dep{Name: "postgres", OK: false, Detail: "no pool"})
	} else if err := sqlDB.PingContext(ctx); err != nil {
		allOK = false
		deps = append(deps, dep{Name: "postgres", OK: false, Detail: "ping failed"})
	} else {
		deps = append(deps, dep{Name: "postgres", OK: true})
	}

	if err := global.RDB.Ping(ctx).Err(); err != nil {
		// Redis 降级不致命：博客可退化为纯 DB 模式
		deps = append(deps, dep{Name: "redis", OK: false, Detail: "degraded"})
	} else {
		deps = append(deps, dep{Name: "redis", OK: true})
	}

	if global.OSS != nil {
		if _, err := global.OSS.BucketExists(ctx, global.CONF.MinIO.PublicDB); err != nil {
			allOK = false
			deps = append(deps, dep{Name: "minio", OK: false, Detail: "bucket unreachable"})
		} else {
			deps = append(deps, dep{Name: "minio", OK: true})
		}
	}

	code := http.StatusOK
	status := "ready"
	if !allOK {
		code = http.StatusServiceUnavailable
		status = "not-ready"
	}
	c.JSON(code, gin.H{"status": status, "deps": deps})
}

var startAt = time.Now()
