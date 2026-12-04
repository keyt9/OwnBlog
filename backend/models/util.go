package models

import "go.uber.org/zap"

// zapErr 把 error 包成 zap 字段，省掉每处 import。
func zapErr(err error) zap.Field { return zap.Error(err) }
