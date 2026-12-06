package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// TraceKey 是 gin.Context 里存放 trace id 的键，中间件写入、这里读出。
const TraceKey = "trace_id"

// UserIDKey 是认证中间件写入当前用户 id 的键。
const UserIDKey = "uid"

// AppError 是 models 层内部传递的「状态码 + 对外文案」错误载体。
// 它不是响应出口——每个 handler 自己写 c.JSON 决定响应格式。
type AppError struct {
	Status int
	Title  string
	Detail string
	Err    error // 内部原因，只进日志，绝不吐给前端
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Title + ": " + e.Err.Error()
	}
	return e.Title
}

func (e *AppError) Unwrap() error { return e.Err }

// 预定义错误。新增错误在这里加，不要在 controller 里现拼字符串。
var (
	ErrInvalidParam = &AppError{Status: http.StatusBadRequest, Title: "参数不合法"}
	ErrUnauthorized = &AppError{Status: http.StatusUnauthorized, Title: "请先登录"}
	ErrForbidden    = &AppError{Status: http.StatusForbidden, Title: "没有操作权限"}
	ErrNotFound     = &AppError{Status: http.StatusNotFound, Title: "资源不存在"}
	ErrConflict     = &AppError{Status: http.StatusConflict, Title: "与当前状态冲突"}
	ErrInternal     = &AppError{Status: http.StatusInternalServerError, Title: "服务暂时不可用"}
)

// WithDetail 返回带 detail 的副本，不改原对象（原对象是包级单例）。
func (e *AppError) WithDetail(detail string) *AppError {
	cp := *e
	cp.Detail = detail
	return &cp
}

// WithErr 挂内部原因，只用于日志。
func (e *AppError) WithErr(err error) *AppError {
	cp := *e
	cp.Err = err
	return &cp
}

// ErrorStatus 从 models 返回的错误里取出「HTTP 状态码 + 对外文案」，供 handler 自己写 c.JSON。
// 纯数据提取，不碰 gin.Context、不决定响应格式。
// 内部原因（Err）绝不返回——500 一律用通用文案，避免泄露表名和 SQL。
func ErrorStatus(err error) (int, string) {
	var ae *AppError
	if !errors.As(err, &ae) {
		return http.StatusInternalServerError, "服务暂时不可用"
	}
	if ae.Status >= http.StatusInternalServerError {
		return ae.Status, "服务暂时不可用"
	}
	if ae.Detail != "" {
		return ae.Status, ae.Detail
	}
	return ae.Status, ae.Title
}

// UserID 取当前登录用户 id，未登录返回 0。
func UserID(c *gin.Context) int64 {
	if v, ok := c.Get(UserIDKey); ok {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}
