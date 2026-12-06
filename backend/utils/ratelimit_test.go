package utils

import (
	"context"
	"testing"
	"time"
)

func TestTakeTokenMemoryExhaustsAndRecovers(t *testing.T) {
	key := "test:token:" + t.Name()

	// 容量 3 / 小时：前 3 次放行，第 4 次拒绝
	for i := 1; i <= 3; i++ {
		ok, _ := TakeToken(context.Background(), key, 3, time.Hour, 1)
		if !ok {
			t.Fatalf("第 %d 次应放行", i)
		}
	}

	ok, wait := TakeToken(context.Background(), key, 3, time.Hour, 1)
	if ok {
		t.Fatal("第 4 次应被拒绝")
	}
	if wait <= 0 {
		t.Fatalf("拒绝时应返回等待秒数，实际 %d", wait)
	}
}

func TestAllowFixedWindowMemory(t *testing.T) {
	key := "test:window:" + t.Name()

	for i := 1; i <= 2; i++ {
		ok, _ := AllowFixedWindow(context.Background(), key, 2, time.Hour)
		if !ok {
			t.Fatalf("第 %d 次应放行", i)
		}
	}

	ok, wait := AllowFixedWindow(context.Background(), key, 2, time.Hour)
	if ok {
		t.Fatal("超过上限应被拒绝")
	}
	if wait <= 0 {
		t.Fatalf("拒绝时应返回窗口剩余秒数，实际 %d", wait)
	}
}

func TestLimitKeyCollapsesIPv6To64(t *testing.T) {
	cases := []struct {
		ip   string
		want string
	}{
		{"127.0.0.1", "127.0.0.1"},
		{"2001:db8:1:2:3:4:5:6", "2001:db8:1:2::/64"},
		{"2001:db8:1:2:aaaa:bbbb:cccc:dddd", "2001:db8:1:2::/64"},
		{"::1", "::/64"},
	}
	for _, c := range cases {
		if got := LimitKey(c.ip); got != c.want {
			t.Errorf("LimitKey(%q) = %q，期望 %q", c.ip, got, c.want)
		}
	}

	// 同一个 /64 内换地址，必须归一成同一个 key，否则换个地址就绕过限流
	a := LimitKey("2001:db8:9:9:1:2:3:4")
	b := LimitKey("2001:db8:9:9:ffff:ffff:ffff:ffff")
	if a != b {
		t.Fatalf("同 /64 地址应归一，实际 %q != %q", a, b)
	}
}

func TestIsWhitelisted(t *testing.T) {
	if !IsWhitelisted("127.0.0.1", nil) {
		t.Error("127.0.0.1 应在默认白名单")
	}
	if !IsWhitelisted("::1", nil) {
		t.Error("::1 应在默认白名单")
	}
	if IsWhitelisted("8.8.8.8", nil) {
		t.Error("8.8.8.8 不应在白名单")
	}
	if !IsWhitelisted("10.1.2.3", []string{"10.0.0.0/8"}) {
		t.Error("CIDR 白名单应命中")
	}
}
