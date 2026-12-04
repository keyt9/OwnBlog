package utils

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// TraceKey 是 gin.Context 里存放 trace id 的键，中间件写入、这里读出。
const TraceKey = "trace_id"

// UIDKey 是认证中间件写入当前用户 id 的键。
const UIDKey = "uid"

// Problem 是 RFC 9457 错误体。全站只有这一种错误格式。
type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
	TraceID  string `json:"traceId,omitempty"`
}

// AppError 是业务错误。status 决定 HTTP 码，type 决定前端 i18n key。
type AppError struct {
	Status int
	Type   string // 短标识，会拼成 https://ownblog.dev/problems/{type}
	Title  string
	Detail string
	Err    error // 内部原因，只进日志，不进响应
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
	ErrInvalidParam = &AppError{Status: http.StatusBadRequest, Type: "invalid-param", Title: "参数不合法"}
	ErrUnauthorized = &AppError{Status: http.StatusUnauthorized, Type: "unauthorized", Title: "请先登录"}
	ErrForbidden    = &AppError{Status: http.StatusForbidden, Type: "forbidden", Title: "没有操作权限"}
	ErrNotFound     = &AppError{Status: http.StatusNotFound, Type: "not-found", Title: "资源不存在"}
	ErrConflict     = &AppError{Status: http.StatusConflict, Type: "conflict", Title: "与当前状态冲突"}
	ErrTooMany      = &AppError{Status: http.StatusTooManyRequests, Type: "too-many-requests", Title: "请求过于频繁"}
	ErrInternal     = &AppError{Status: http.StatusInternalServerError, Type: "internal", Title: "服务暂时不可用"}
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

// OK 返回 200 与资源本身，不套 { code, data } 包装。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

// Created 返回 201，并带上 Location 头。
func Created(c *gin.Context, data any, location string) {
	if location != "" {
		c.Header("Location", location)
	}
	c.JSON(http.StatusCreated, data)
}

// NoContent 返回 204 空体。
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Fail 按 AppError 输出 problem+json。
// 500 的 detail 固定一句通用话，绝不把 err.Error() 塞进去——会泄露表和 SQL。
func Fail(c *gin.Context, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = ErrInternal.WithErr(err)
	}

	detail := appErr.Detail
	if appErr.Status >= http.StatusInternalServerError {
		detail = ""
	}

	problem := Problem{
		Type:     "https://ownblog.dev/problems/" + appErr.Type,
		Title:    appErr.Title,
		Status:   appErr.Status,
		Detail:   detail,
		Instance: c.Request.URL.Path,
		TraceID:  c.GetString(TraceKey),
	}
	c.Header("Content-Type", "application/problem+json; charset=utf-8")
	c.AbortWithStatusJSON(appErr.Status, problem)
}

// FailDetail 是带说明的快捷方式，用在参数校验这类需要提示具体字段的地方。
func FailDetail(c *gin.Context, base *AppError, detail string) {
	Fail(c, base.WithDetail(detail))
}

// UID 取当前登录用户 id，未登录返回 0。
func UID(c *gin.Context) int64 {
	if v, ok := c.Get(UIDKey); ok {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}
