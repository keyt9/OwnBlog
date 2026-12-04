package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 是全局配置的结构体镜像。
// 优先级：环境变量 > 配置文件 > 代码默认值（viper 自动处理前两层）。
type Config struct {
	App   AppConfig   `mapstructure:"app"`
	DB    DBConfig    `mapstructure:"db"`
	Redis RedisConfig `mapstructure:"redis"`
	JWT   JWTConfig   `mapstructure:"jwt"`
	MinIO MinIOConfig `mapstructure:"minio"`
	Log   LogConfig   `mapstructure:"log"`
}

type AppConfig struct {
	Name   string `mapstructure:"name"`
	Env    string `mapstructure:"env"` // dev / test / prod
	Port   string `mapstructure:"port"`
	Debug  bool   `mapstructure:"debug"`
	Secret string `mapstructure:"secret"`
}

type DBConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	Name            string `mapstructure:"name"`
	SSLMode         string `mapstructure:"sslmode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime_min"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	AccessSecret  string `mapstructure:"access_secret"`
	RefreshSecret string `mapstructure:"refresh_secret"`
	AccessTTLMin  int    `mapstructure:"access_ttl_min"`
	RefreshTTLDay int    `mapstructure:"refresh_ttl_day"`
	Issuer        string `mapstructure:"issuer"`
}

type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	UseSSL    bool   `mapstructure:"use_ssl"`
	PublicDB  string `mapstructure:"public_bucket"`
	PrivateDB string `mapstructure:"private_bucket"`
	Region    string `mapstructure:"region"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

// DSN 拼 PostgreSQL 连接串。
func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// Load 读配置。路径可由 APP_CONFIG 指定，默认 ./config.yaml。
func Load() (*Config, error) {
	path := viper.GetString("config")
	if path == "" {
		path = "./config.yaml"
	}

	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	v.SetEnvPrefix("OWNBLOG")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 默认值：最小可跑
	v.SetDefault("app.name", "ownblog")
	v.SetDefault("app.env", "dev")
	v.SetDefault("app.port", "8080")
	v.SetDefault("db.host", "127.0.0.1")
	v.SetDefault("db.port", 5432)
	v.SetDefault("db.sslmode", "disable")
	v.SetDefault("db.max_open_conns", 20)
	v.SetDefault("db.max_idle_conns", 10)
	v.SetDefault("db.conn_max_lifetime_min", 30)
	v.SetDefault("redis.addr", "127.0.0.1:6379")
	v.SetDefault("jwt.access_ttl_min", 120)
	v.SetDefault("jwt.refresh_ttl_day", 7)
	v.SetDefault("jwt.issuer", "ownblog")
	v.SetDefault("minio.endpoint", "127.0.0.1:9000")
	v.SetDefault("minio.public_bucket", "ownblog-public")
	v.SetDefault("minio.private_bucket", "ownblog-private")
	v.SetDefault("log.level", "info")

	// viper 的 AutomaticEnv 对 Unmarshal 无效：必须显式 BindEnv，否则
	// OWNBLOG_APP_PORT 这类环境变量会被静默忽略（容器部署时会踩这个坑）。
	for _, key := range []string{
		"app.name", "app.env", "app.port", "app.debug",
		"db.host", "db.port", "db.user", "db.password", "db.name", "db.sslmode",
		"redis.addr", "redis.password", "redis.db",
		"jwt.access_secret", "jwt.refresh_secret",
		"minio.endpoint", "minio.access_key", "minio.secret_key",
		"minio.public_bucket", "minio.private_bucket",
		"log.level",
	} {
		if err := v.BindEnv(key); err != nil {
			return nil, fmt.Errorf("绑定环境变量失败 %s: %w", key, err)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}
	return &c, nil
}

// IsProd 判断是否生产环境（控制 AutoMigrate、日志格式等）。
func (c *Config) IsProd() bool { return c.App.Env == "prod" }
