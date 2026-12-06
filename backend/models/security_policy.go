package models

import (
	"context"
	"encoding/json"
)

// securityPolicy 只取注册相关字段，其余字段由 middlewares 自己解析。
// 阈值改了要立刻生效，所以不写死。
type securityPolicy struct {
	RegisterPerHour int `json:"registerPerHour"`
	RegisterPerDay  int `json:"registerPerDay"`
}

func readSecurityPolicy(ctx context.Context) securityPolicy {
	p := securityPolicy{RegisterPerHour: 3, RegisterPerDay: 10}
	raw := GetSetting(ctx, "security_policy")
	if raw == "" {
		return p
	}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return securityPolicy{RegisterPerHour: 3, RegisterPerDay: 10}
	}
	if p.RegisterPerHour <= 0 {
		p.RegisterPerHour = 3
	}
	if p.RegisterPerDay <= 0 {
		p.RegisterPerDay = 10
	}
	return p
}

// RegisterPerDay 返回单 IP 每日注册上限。
func RegisterPerDay(ctx context.Context) int {
	return readSecurityPolicy(ctx).RegisterPerDay
}

// RegisterAllowed 读取 feature_flags.allowRegister，缺省视为允许。
func RegisterAllowed(ctx context.Context) bool {
	raw := GetSetting(ctx, "feature_flags")
	if raw == "" {
		return true
	}
	var flags struct {
		AllowRegister *bool `json:"allowRegister"`
	}
	if err := json.Unmarshal([]byte(raw), &flags); err != nil {
		return true
	}
	if flags.AllowRegister == nil {
		return true
	}
	return *flags.AllowRegister
}
