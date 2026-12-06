package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRouteLimitReturns429WithRetryAfter(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/limited", RouteLimit(map[string]LimitRule{
		"/limited": {Bucket: 2, Per: time.Minute},
	}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	call := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/limited", nil)
		// 固定一个非白名单 IP，避免落到 127.0.0.1 直接放行
		req.RemoteAddr = "203.0.113.9:5678"
		r.ServeHTTP(w, req)
		return w
	}

	for i := 1; i <= 2; i++ {
		if w := call(); w.Code != http.StatusOK {
			t.Fatalf("第 %d 次应 200，实际 %d", i, w.Code)
		}
	}

	w := call()
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("第 3 次应 429，实际 %d", w.Code)
	}
	if ra := w.Header().Get("Retry-After"); ra == "" {
		t.Fatal("429 必须带 Retry-After")
	} else if n, err := strconv.Atoi(ra); err != nil || n <= 0 {
		t.Fatalf("Retry-After 应为正整数秒，实际 %q", ra)
	}
}

func TestRouteLimitSkipsWhitelistedIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/white", RouteLimit(map[string]LimitRule{
		"/white": {Bucket: 1, Per: time.Minute},
	}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 1; i <= 5; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/white", nil)
		req.RemoteAddr = "127.0.0.1:1234"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("白名单 IP 第 %d 次不应被限流，实际 %d", i, w.Code)
		}
	}
}

func TestRouteLimitOnlyAppliesToConfiguredRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/free", RouteLimit(map[string]LimitRule{
		"/limited": {Bucket: 1, Per: time.Minute},
	}), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	for i := 1; i <= 10; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/free", nil)
		req.RemoteAddr = "203.0.113.10:5678"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("未配置规则的路由不应限流，第 %d 次返回 %d", i, w.Code)
		}
	}
}
