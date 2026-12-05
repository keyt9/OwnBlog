package models

import (
	"context"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"ownblog/global"
	"ownblog/utils"
)

// InitDB 连库并配置连接池。
// 池参数很重要：默认不设上限，突发流量会把 PG 的 max_connections 打满，
// 后面所有请求都在等连接，表现是"整个服务卡住"。
func InitDB() *gorm.DB {
	cfg := global.CONF.DB

	logLevel := gormlogger.Warn
	if global.CONF.App.Debug {
		logLevel = gormlogger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger:  gormlogger.Default.LogMode(logLevel),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		global.LOG.Fatal("连接数据库失败", zap.Error(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		global.LOG.Fatal("获取 sql.DB 失败", zap.Error(err))
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Minute)

	// 开发环境才 AutoMigrate，且只用于本地快速验证模型；
	// 表结构唯一来源是 migrations/schema.sql。
	if global.CONF.App.Env == "dev" && os.Getenv("OWNBLOG_AUTOMIGRATE") == "1" {
		if err := db.AutoMigrate(&User{}, &Post{}, &Category{}, &Tag{}, &Setting{}); err != nil {
			global.LOG.Warn("AutoMigrate 失败（不影响启动，用 schema.sql 建表）", zap.Error(err))
		}
	}

	return db
}

// InitRedis 连缓存。连不上不致命：博客可以退化成纯 DB 模式。
func InitRedis() *redis.Client {
	cfg := global.CONF.Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
		PoolSize:     20,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		global.LOG.Warn("Redis 不可用，缓存与限流将降级", zap.Error(err))
	} else {
		global.LOG.Info("Redis 已连接", zap.String("addr", cfg.Addr))
	}
	return rdb
}

// SeedBaseData 幂等创建超管账号与站点配置。
// 为什么不在 seed.sql 里：密码要 bcrypt，SQL 算不出来。
func SeedBaseData() {
	ctx := context.Background()

	username := os.Getenv("OWNBLOG_ADMIN_USER")
	if username == "" {
		username = "admin"
	}
	password := os.Getenv("OWNBLOG_ADMIN_PASSWORD")
	if password == "" {
		password = "admin123456"
	}

	var count int64
	if err := global.DB.WithContext(ctx).Model(&User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		global.LOG.Error("查询管理员账号失败", zap.Error(err))
		return
	}

	if count == 0 {
		hash, err := utils.HashPassword(password)
		if err != nil {
			global.LOG.Error("生成密码哈希失败", zap.Error(err))
			return
		}
		u := &User{
			Username:     username,
			Email:        username + "@ownblog.local",
			PasswordHash: hash,
			Nickname:     "站长",
			Status:       1,
		}
		if err := global.DB.WithContext(ctx).Create(u).Error; err != nil {
			global.LOG.Error("创建管理员失败", zap.Error(err))
			return
		}
		// 绑 super_admin
		if err := global.DB.WithContext(ctx).Exec(`
			INSERT INTO user_roles (user_id, role_id)
			SELECT ?, id FROM roles WHERE code = 'super_admin'
			ON CONFLICT DO NOTHING`, u.ID).Error; err != nil {
			global.LOG.Warn("绑定 super_admin 角色失败", zap.Error(err))
		}
		global.LOG.Info("已创建管理员账号", zap.String("username", username))
	}

	// 站点配置兜底（seed.sql 没跑时也能启动）
	var n int64
	if err := global.DB.WithContext(ctx).Model(&Setting{}).Where("key = ?", "site_info").Count(&n).Error; err != nil {
		global.LOG.Warn("查询站点配置失败", zap.Error(err))
	}
	if n == 0 {
		if err := global.DB.WithContext(ctx).Create(&Setting{
			Key:         "site_info",
			Value:       `{"title":"OwnBlog","subtitle":"写代码，也写生活","author":"站长","description":"","keywords":[],"icp":"","social":{"github":"","email":"","juejin":""}}`,
			Description: "站点基本信息",
		}).Error; err != nil {
			global.LOG.Warn("写入站点配置兜底失败", zap.Error(err))
		}
	}
}
