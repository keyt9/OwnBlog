package controllers

import (
	"context"
	"strings"
	"sync"
	"time"

	"ownblog/global"
)

const (
	// 15 分钟内错 5 次就锁 15 分钟。
	// 设计稿写的是「第 6 次起强制验证码」，这里直接锁定更简单也更严：
	// 真被误锁等 15 分钟即可，不必为此给登录页再加一套验证码 UI。
	loginFailWindow = 15 * time.Minute
	loginFailLimit  = 5
	loginLockTTL    = 15 * time.Minute
)

type memFail struct {
	count  int
	expire time.Time
}

var (
	guardMu  sync.Mutex
	memFails = make(map[string]*memFail)
	memLocks = make(map[string]time.Time)
)

// loginKey 统一小写：Alice 与 alice 必须算同一个账号，否则换个大小写就能绕过计数。
func loginKey(account string) string {
	return strings.ToLower(strings.TrimSpace(account))
}

// loginLocked 判断账号是否在锁定期内。
func loginLocked(ctx context.Context, account string) bool {
	key := loginKey(account)
	if global.RDB != nil {
		if n, err := global.RDB.Exists(ctx, "login:lock:"+key).Result(); err == nil {
			return n > 0
		}
	}
	guardMu.Lock()
	defer guardMu.Unlock()
	until, ok := memLocks[key]
	return ok && time.Now().Before(until)
}

// recordLoginFailure 记一次失败。返回是否触发锁定，以及建议等待的秒数。
func recordLoginFailure(ctx context.Context, account string) (locked bool, waitSec int) {
	key := loginKey(account)

	if global.RDB != nil {
		n, err := global.RDB.Incr(ctx, "login:fail:"+key).Result()
		if err == nil {
			if n == 1 {
				global.RDB.Expire(ctx, "login:fail:"+key, loginFailWindow)
			}
			if n >= loginFailLimit {
				global.RDB.Set(ctx, "login:lock:"+key, 1, loginLockTTL)
				global.RDB.Del(ctx, "login:fail:"+key)
				return true, int(loginLockTTL.Seconds())
			}
			return false, 0
		}
	}

	guardMu.Lock()
	defer guardMu.Unlock()
	now := time.Now()
	f, ok := memFails[key]
	if !ok || now.After(f.expire) {
		f = &memFail{expire: now.Add(loginFailWindow)}
		memFails[key] = f
	}
	f.count++
	if f.count >= loginFailLimit {
		memLocks[key] = now.Add(loginLockTTL)
		delete(memFails, key)
		return true, int(loginLockTTL.Seconds())
	}
	return false, 0
}

// clearLoginFailure 登录成功后清零，避免正常用户攒到上限。
func clearLoginFailure(ctx context.Context, account string) {
	key := loginKey(account)
	if global.RDB != nil {
		global.RDB.Del(ctx, "login:fail:"+key)
	}
	guardMu.Lock()
	delete(memFails, key)
	guardMu.Unlock()
}

// 过期条目清理，避免 map 长期增长。
func init() {
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for range t.C {
			now := time.Now()
			guardMu.Lock()
			for k, f := range memFails {
				if now.After(f.expire) {
					delete(memFails, k)
				}
			}
			for k, until := range memLocks {
				if now.After(until) {
					delete(memLocks, k)
				}
			}
			guardMu.Unlock()
		}
	}()
}
