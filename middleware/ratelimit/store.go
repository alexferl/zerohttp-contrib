package ratelimit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"

	zratelimit "github.com/alexferl/zerohttp/middleware/ratelimit"
	"github.com/redis/go-redis/v9"
)

// RedisClient is the interface for Redis operations used by RedisStore.
// This interface allows for mocking in tests and accepts:
//   - *redis.Client (single-node Redis)
//   - *redis.ClusterClient (Redis Cluster)
//   - redis.UniversalClient (abstract client for any Redis deployment)
type RedisClient interface {
	ZRemRangeByScore(ctx context.Context, key string, min, max string) *redis.IntCmd
	ZCard(ctx context.Context, key string) *redis.IntCmd
	ZRangeWithScores(ctx context.Context, key string, start, stop int64) *redis.ZSliceCmd
	ZAdd(ctx context.Context, key string, members ...redis.Z) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	Incr(ctx context.Context, key string) *redis.IntCmd
	ExpireNX(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
	Close() error
}

// tokenBucketScript is a Lua script that atomically handles token bucket rate limiting.
// Keys: [bucket_key]
// Args: [capacity, refill_rate_per_second, now_unix_millis]
// Returns: [allowed (1 or 0), remaining_tokens, reset_time_unix_millis]
const tokenBucketScript = `
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
local tokens = tonumber(bucket[1])
local last_refill = tonumber(bucket[2])

if tokens == nil then
    tokens = capacity - 1
    redis.call('HMSET', key, 'tokens', tokens, 'last_refill', now)
    redis.call('EXPIRE', key, math.ceil(capacity / refill_rate))
    return {1, tokens, math.floor(now + (1 / refill_rate) * 1000)}
end

local elapsed = (now - last_refill) / 1000.0
local refill = elapsed * refill_rate
tokens = math.min(capacity, tokens + refill)

if tokens >= 1 then
    tokens = tokens - 1
    redis.call('HMSET', key, 'tokens', tokens, 'last_refill', now)
    local reset_time = now + math.ceil((1 - tokens) / refill_rate * 1000)
    return {1, math.floor(tokens), reset_time}
else
    -- Persist the refilled tokens too. Otherwise every denied request
    -- discards the accumulated refill and the bucket never recovers.
    redis.call('HMSET', key, 'tokens', tokens, 'last_refill', now)
    local reset_time = now + math.ceil((1 - tokens) / refill_rate * 1000)
    return {0, 0, reset_time}
end
`

// fixedWindowScript atomically increments the counter and applies the window
// TTL. Keys: [counter_key]. Args: [window_ms]. Returns: [count, ttl_ms].
const fixedWindowScript = `
local key = KEYS[1]
local window_ms = tonumber(ARGV[1])

local count = redis.call('INCR', key)
local ttl = redis.call('PTTL', key)
if count == 1 or ttl < 0 then
    redis.call('PEXPIRE', key, window_ms)
    ttl = window_ms
end
return {count, ttl}
`

// slidingWindowScript atomically trims, counts, and records a request.
// Keys: [sorted_set_key]. Args: [now_ms, window_start_ms, rate, window_ms, member].
// Returns: [allowed (1 or 0), remaining, reset_time_ms].
const slidingWindowScript = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window_start = tonumber(ARGV[2])
local rate = tonumber(ARGV[3])
local window_ms = tonumber(ARGV[4])
local member = ARGV[5]

redis.call('ZREMRANGEBYSCORE', key, '-inf', window_start)
local count = redis.call('ZCARD', key)

if count >= rate then
    local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
    local reset = now + window_ms
    if oldest[2] then reset = tonumber(oldest[2]) + window_ms end
    return {0, 0, reset}
end

redis.call('ZADD', key, now, member)
redis.call('PEXPIRE', key, window_ms)

local oldest = redis.call('ZRANGE', key, 0, 0, 'WITHSCORES')
local reset = now + window_ms
if oldest[2] then reset = tonumber(oldest[2]) + window_ms end
return {1, rate - count - 1, reset}
`

// RedisStoreConfig configures the RedisStore.
type RedisStoreConfig struct {
	// Algorithm is the rate limiting algorithm to use.
	// Default: TokenBucket
	Algorithm zratelimit.Algorithm

	// Window is the time window for rate limiting.
	// Default: 1 minute
	Window time.Duration

	// Rate is the maximum number of requests allowed in the window.
	// Default: 100
	Rate int

	// KeyPrefix is the prefix for Redis keys.
	// Default: "ratelimit:"
	KeyPrefix string
}

// DefaultRedisStoreConfig is the default configuration for RedisStore.
var DefaultRedisStoreConfig = RedisStoreConfig{
	Algorithm: zratelimit.TokenBucket,
	Window:    time.Minute,
	Rate:      100,
	KeyPrefix: "ratelimit:",
}

// RedisStore implements ratelimit.Store using Redis for distributed
// rate limiting across multiple server instances.
type RedisStore struct {
	client       RedisClient
	window       time.Duration
	rate         int
	algorithm    zratelimit.Algorithm
	keyPrefix    string
	memberPrefix string
	seq          atomic.Uint64
}

// NewRedisStore creates a new Redis-backed rate limit store.
// This allows rate limiting to work across multiple server instances.
// The client can be *redis.Client, *redis.ClusterClient, redis.UniversalClient, or any type
// implementing the RedisClient interface.
//
// Configuration is applied via variadic RedisStoreConfig (allowing inline construction).
// If no config is provided, defaults are used.
// If multiple configs are provided, the first one is used.
// Fields not explicitly set in the config will use defaults.
func NewRedisStore(client RedisClient, cfg ...RedisStoreConfig) *RedisStore {
	c := DefaultRedisStoreConfig
	if len(cfg) > 0 {
		userCfg := cfg[0]
		if userCfg.Algorithm != "" {
			c.Algorithm = userCfg.Algorithm
		}
		if userCfg.Window != 0 {
			c.Window = userCfg.Window
		}
		if userCfg.Rate != 0 {
			c.Rate = userCfg.Rate
		}
		if userCfg.KeyPrefix != "" {
			c.KeyPrefix = userCfg.KeyPrefix
		}
	}

	// A per-store prefix keeps sorted-set members unique across processes
	// even when two requests share the same nanosecond timestamp.
	var prefixBytes [8]byte
	_, _ = rand.Read(prefixBytes[:])

	return &RedisStore{
		client:       client,
		window:       c.Window,
		rate:         c.Rate,
		algorithm:    c.Algorithm,
		keyPrefix:    c.KeyPrefix,
		memberPrefix: hex.EncodeToString(prefixBytes[:]),
	}
}

// CheckAndRecord implements the Store interface using Redis.
// Dispatches to the appropriate algorithm implementation.
func (s *RedisStore) CheckAndRecord(ctx context.Context, key string, now time.Time) (bool, int, time.Time) {
	switch s.algorithm {
	case zratelimit.TokenBucket:
		return s.checkTokenBucket(ctx, key, now)
	case zratelimit.FixedWindow:
		return s.checkFixedWindow(ctx, key, now)
	case zratelimit.SlidingWindow:
		return s.checkSlidingWindow(ctx, key, now)
	default:
		return s.checkTokenBucket(ctx, key, now)
	}
}

// checkTokenBucket implements the token bucket algorithm using a Lua script
// for atomic operations. Supports burst by accumulating unused tokens.
func (s *RedisStore) checkTokenBucket(ctx context.Context, key string, now time.Time) (bool, int, time.Time) {
	redisKey := s.keyPrefix + "tb:" + key
	capacity := float64(s.rate)
	refillRate := capacity / s.window.Seconds() // tokens per second

	result, err := s.client.Eval(ctx, tokenBucketScript, []string{redisKey}, capacity, refillRate, now.UnixMilli()).Result()
	if err != nil {
		// On error, allow the request (fail open)
		return true, s.rate - 1, now.Add(s.window)
	}

	values, ok := result.([]interface{})
	if !ok || len(values) != 3 {
		return true, s.rate - 1, now.Add(s.window)
	}

	allowed := values[0].(int64) == 1
	remaining := int(values[1].(int64))
	resetTime := time.UnixMilli(values[2].(int64))

	return allowed, remaining, resetTime
}

// checkFixedWindow implements the fixed window counter algorithm.
// Uses INCR with EXPIRE for atomic counter operations.
func (s *RedisStore) checkFixedWindow(ctx context.Context, key string, now time.Time) (bool, int, time.Time) {
	redisKey := s.keyPrefix + "fw:" + key
	windowMs := s.window.Milliseconds()

	result, err := s.client.Eval(ctx, fixedWindowScript, []string{redisKey}, windowMs).Result()
	if err != nil {
		// On error, allow the request (fail open)
		return true, s.rate - 1, now.Add(s.window)
	}

	values, ok := result.([]interface{})
	if !ok || len(values) != 2 {
		return true, s.rate - 1, now.Add(s.window)
	}

	count := values[0].(int64)
	ttlMs := values[1].(int64)
	resetTime := now.Add(time.Duration(ttlMs) * time.Millisecond)
	if ttlMs <= 0 {
		resetTime = now.Add(s.window)
	}

	if int(count) > s.rate {
		return false, 0, resetTime
	}

	return true, s.rate - int(count), resetTime
}

// checkSlidingWindow implements the sliding window algorithm using Redis sorted sets.
// Tracks individual request timestamps for precise rate limiting.
func (s *RedisStore) checkSlidingWindow(ctx context.Context, key string, now time.Time) (bool, int, time.Time) {
	windowStart := now.Add(-s.window)
	redisKey := s.keyPrefix + "sw:" + key
	member := fmt.Sprintf("%s:%d:%d", s.memberPrefix, now.UnixNano(), s.seq.Add(1))

	result, err := s.client.Eval(ctx, slidingWindowScript, []string{redisKey},
		now.UnixMilli(),
		windowStart.UnixMilli(),
		s.rate,
		s.window.Milliseconds(),
		member,
	).Result()
	if err != nil {
		// On error, allow the request (fail open)
		return true, s.rate - 1, now.Add(s.window)
	}

	values, ok := result.([]interface{})
	if !ok || len(values) != 3 {
		return true, s.rate - 1, now.Add(s.window)
	}

	allowed := values[0].(int64) == 1
	remaining := int(values[1].(int64))
	resetTime := time.UnixMilli(values[2].(int64))

	return allowed, remaining, resetTime
}

// Close closes the Redis connection.
// Returns an error if the close operation fails.
func (s *RedisStore) Close() error {
	return s.client.Close()
}
