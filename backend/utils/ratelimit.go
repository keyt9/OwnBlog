package utils

import (
	"context"
	"math"
	"sync"
	"time"

	"go.uber.org/zap"

	"ownblog/global"
)

// tokenBucketLua 原子完成「按流逝时间补令牌 → 判断 → 扣减」。
// 时间取 Redis 的 TIME，避免多实例本地时钟漂移把桶算错。
// 返回 {是否允许(1/0), 还需等待毫秒}
const tokenBucketLua = `
local cap  = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local need = tonumber(ARGV[3])

local t = redis.call('TIME')
local now = tonumber(t[1]) * 1000 + math.floor(tonumber(t[2]) / 1000)

local data = redis.call('HMGET', KEYS[1], 'tokens', 'ts')
local tokens = tonumber(data[1]) or cap
local ts = tonumber(data[2]) or now
local delta = math.max(0, now - ts) / 1000.0
tokens = math.min(cap, tokens + delta * rate)

if tokens < need then
  local waitMs = math.ceil((need - tokens) / rate * 1000)
  redis.call('HMSET', KEYS[1], 'tokens', tokens, 'ts', now)
  redis.call('PEXPIRE', KEYS[1], 90000)
  return {0, waitMs}
end
redis.call('HMSET', KEYS[1], 'tokens', tokens - need, 'ts', now)
redis.call('PEXPIRE', KEYS[1], 90000)
return {1, 0}
`

// fixedWindowLua：只有第一次 INCR 才设 TTL。
// 否则每次请求都续期，固定窗口会退化成"永不过期"的计数器。
const fixedWindowLua = `
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
local ttl = redis.call('PTTL', KEYS[1])
return {n, ttl}
`

// TakeToken 令牌桶取一个（或 need 个）令牌。
// 返回是否允许；被拒时第二个返回值是建议等待的秒数（写进 Retry-After）。
// Redis 不可用时降级到进程内内存桶：单实例与 Redis 等价，
// 多实例各自计数，精度下降但仍有基础保护。
func TakeToken(ctx context.Context, key string, capacity int, per time.Duration, need int) (bool, int) {
	if capacity <= 0 || per <= 0 || need <= 0 {
		return true, 0
	}
	if global.RDB != nil {
		ok, wait, err := takeTokenRedis(ctx, key, capacity, per, need)
		if err == nil {
			return ok, wait
		}
		if global.LOG != nil {
			global.LOG.Warn("限流 Redis 不可用，降级到内存桶", zap.String("key", key), zap.Error(err))
		}
	}
	return takeTokenMemory(key, capacity, per, need)
}

func takeTokenRedis(ctx context.Context, key string, capacity int, per time.Duration, need int) (bool, int, error) {
	rate := float64(capacity) / per.Seconds()
	res, err := global.RDB.Eval(ctx, tokenBucketLua, []string{key}, capacity, rate, need).Int64Slice()
	if err != nil {
		return false, 0, err
	}
	if len(res) < 2 {
		return false, 0, nil
	}
	return res[0] == 1, int(math.Ceil(float64(res[1]) / 1000.0)), nil
}

// AllowFixedWindow 固定窗口计数，用于"3 次/小时 + 10 次/天"这类两档限制里的大窗口。
// 返回是否允许；被拒时第二个值是窗口剩余秒数。
func AllowFixedWindow(ctx context.Context, key string, limit int, window time.Duration) (bool, int) {
	if limit <= 0 || window <= 0 {
		return true, 0
	}
	if global.RDB != nil {
		n, ttlMs, err := fixedWindowRedis(ctx, key, window)
		if err == nil {
			if n > int64(limit) {
				return false, int(math.Ceil(float64(ttlMs) / 1000.0))
			}
			return true, 0
		}
		if global.LOG != nil {
			global.LOG.Warn("固定窗口 Redis 不可用，降级到内存", zap.String("key", key), zap.Error(err))
		}
	}
	return fixedWindowMemory(key, limit, window)
}

func fixedWindowRedis(ctx context.Context, key string, window time.Duration) (int64, int64, error) {
	res, err := global.RDB.Eval(ctx, fixedWindowLua, []string{key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return 0, 0, err
	}
	if len(res) < 2 {
		return 0, 0, nil
	}
	return res[0], res[1], nil
}

// ---------- 进程内兜底 ----------

type memBucket struct {
	tokens float64
	last   time.Time
	expire time.Time
}

type memWindow struct {
	count  int
	expire time.Time
}

var (
	memMu      sync.Mutex
	memBuckets = make(map[string]*memBucket)
	memWindows = make(map[string]*memWindow)
)

func takeTokenMemory(key string, capacity int, per time.Duration, need int) (bool, int) {
	rate := float64(capacity) / per.Seconds()
	now := time.Now()

	memMu.Lock()
	b, ok := memBuckets[key]
	if !ok || now.After(b.expire) {
		b = &memBucket{tokens: float64(capacity), last: now}
		memBuckets[key] = b
	}
	b.tokens = math.Min(float64(capacity), b.tokens+now.Sub(b.last).Seconds()*rate)
	b.last = now
	b.expire = now.Add(90 * time.Second)

	if b.tokens < float64(need) {
		wait := math.Ceil((float64(need) - b.tokens) / rate)
		memMu.Unlock()
		return false, int(wait)
	}
	b.tokens -= float64(need)
	memMu.Unlock()
	return true, 0
}

func fixedWindowMemory(key string, limit int, window time.Duration) (bool, int) {
	now := time.Now()

	memMu.Lock()
	w, ok := memWindows[key]
	if !ok || now.After(w.expire) {
		w = &memWindow{count: 0, expire: now.Add(window)}
		memWindows[key] = w
	}
	w.count++
	over := w.count > limit
	remaining := int(math.Ceil(w.expire.Sub(now).Seconds()))
	memMu.Unlock()

	if over {
		if remaining < 0 {
			remaining = 0
		}
		return false, remaining
	}
	return true, 0
}

// 定期清理过期条目，避免 Redis 挂久了内存无限涨。
func init() {
	go func() {
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for range t.C {
			now := time.Now()
			memMu.Lock()
			for k, b := range memBuckets {
				if now.After(b.expire) {
					delete(memBuckets, k)
				}
			}
			for k, w := range memWindows {
				if now.After(w.expire) {
					delete(memWindows, k)
				}
			}
			memMu.Unlock()
		}
	}()
}
