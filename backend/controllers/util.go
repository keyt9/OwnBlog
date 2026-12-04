package controllers

import "encoding/json"

// rawJSON 把数据库里的 JSONB 字符串转成可直接序列化的对象。
// 解析失败返回 nil，不让一条脏配置把整个接口打挂。
func rawJSON(s string) any {
	if s == "" {
		return nil
	}
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return nil
	}
	return v
}
