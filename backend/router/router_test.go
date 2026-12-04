package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"ownblog/config"
	"ownblog/global"
)

// TestHealthz 是唯一一个不依赖数据库的端到端检查：
// 验证路由注册、中间件链（RequestID / AccessLog / CORS / Recovery）与探针出参。
func TestHealthz(t *testing.T) {
	global.CONF = &config.Config{App: config.AppConfig{Env: "test", Port: "0"}}
	global.LOG = newNopLogger()

	r := Setup()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d，body=%s", w.Code, w.Body.String())
	}
	if w.Header().Get("X-Trace-Id") == "" {
		t.Fatal("响应缺少 X-Trace-Id，说明 RequestID 中间件没生效")
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应不是合法 JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status 字段应为 ok，实际 %v", body["status"])
	}
}

// TestCORSProsibt 验证 OPTIONS 预检直接 204，且不吃限流配额。
func TestCORSPreflight(t *testing.T) {
	global.CONF = &config.Config{App: config.AppConfig{Env: "test"}}
	global.LOG = newNopLogger()

	r := Setup()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/posts/list", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("预检应返回 204，实际 %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("开发环境应放行 localhost 来源，实际 %q", got)
	}
}

// TestProblemJSON 验证未登录访问受保护接口返回 problem+json 而不是 200 包装。
func TestProblemJSON(t *testing.T) {
	global.CONF = &config.Config{App: config.AppConfig{Env: "test"}}
	global.LOG = newNopLogger()

	r := Setup()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users/profile", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("未登录应返回 401，实际 %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/problem+json; charset=utf-8" {
		t.Fatalf("错误响应应为 problem+json，实际 %q", ct)
	}

	var p map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatalf("错误体不是合法 JSON: %v", err)
	}
	if p["status"] != float64(401) {
		t.Fatalf("错误体 status 应为 401，实际 %v", p["status"])
	}
	if _, ok := p["code"]; ok {
		t.Fatal("不应出现业务码 code 字段——全站只用 HTTP 状态码")
	}
}

// newNopLogger 返回一个丢弃输出的 logger，测试里不刷屏。
func newNopLogger() *zap.Logger { return zap.NewNop() }
