package global

import (
	"github.com/minio/minio-go/v7"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"ownblog/config"
)

// 单例。只在 main.go 启动时赋值，其余代码只读。
// 禁止在业务代码里 new 连接——那样连接池会失控。
var (
	CONF *config.Config
	DB   *gorm.DB
	RDB  *redis.Client
	LOG  *zap.Logger
	OSS  *minio.Client
)
