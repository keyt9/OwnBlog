package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"ownblog/config"
	"ownblog/global"
	"ownblog/models"
	"ownblog/router"
	"ownblog/utils"
)

func main() {
	// 1. 配置
	cfg, err := config.Load()
	if err != nil {
		panic("加载配置失败: " + err.Error())
	}
	global.CONF = cfg

	// 2. 日志
	global.LOG = utils.NewLogger(cfg.Log.Level, cfg.IsProd())
	defer func() { _ = global.LOG.Sync() }()
	global.LOG.Info("启动中",
		zap.String("app", cfg.App.Name),
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	// 3. 数据层
	global.DB = models.InitDB()
	global.RDB = models.InitRedis()
	global.OSS = initMinIO()

	// 4. 基础数据（幂等）
	models.SeedBaseData()

	// 5. 路由
	r := router.Setup()

	// 6. HTTP Server：显式超时，避免慢连接把 goroutine 堆满
	srv := &http.Server{
		Addr:              ":" + cfg.App.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	go func() {
		global.LOG.Info("HTTP 已监听", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			global.LOG.Fatal("监听失败", zap.Error(err))
		}
	}()

	// 7. 优雅退出：先停止收新请求，再等在途请求跑完
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	global.LOG.Info("收到退出信号，开始优雅关闭")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		global.LOG.Error("强制关闭", zap.Error(err))
	}
	global.LOG.Info("已退出")
}

// initMinIO 连对象存储并把两个 bucket 备好。
// 连不上不致命：不传图时博客照常能看，只是上传会报错。
func initMinIO() *minio.Client {
	cfg := global.CONF.MinIO
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		global.LOG.Warn("MinIO 初始化失败，上传功能不可用", zap.Error(err))
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	for _, b := range []string{cfg.PublicDB, cfg.PrivateDB} {
		exists, err := client.BucketExists(ctx, b)
		if err != nil {
			global.LOG.Warn("MinIO 不可达，上传功能不可用",
				zap.String("bucket", b), zap.Error(err))
			return client
		}
		if !exists {
			if err := client.MakeBucket(ctx, b, minio.MakeBucketOptions{Region: cfg.Region}); err != nil {
				global.LOG.Warn("创建 bucket 失败", zap.String("bucket", b), zap.Error(err))
			} else {
				global.LOG.Info("已创建 bucket", zap.String("bucket", b))
			}
		}
	}
	return client
}
