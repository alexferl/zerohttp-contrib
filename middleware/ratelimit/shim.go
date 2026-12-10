package ratelimit

import redisratelimit "github.com/alexferl/zerohttp-contrib/middleware/ratelimit/redis"

// RedisClient is the legacy name for the Redis leaf's Client interface.
type RedisClient = redisratelimit.Client

// RedisStoreConfig is the legacy name for the Redis leaf's Config type.
type RedisStoreConfig = redisratelimit.Config

// DefaultRedisStoreConfig is the default store configuration.
var DefaultRedisStoreConfig = redisratelimit.DefaultConfig

// RedisStore is the legacy name for the Redis leaf's Store type.
type RedisStore = redisratelimit.Store

// NewRedisStore creates a Redis-backed rate-limit store.
func NewRedisStore(client RedisClient, cfg ...RedisStoreConfig) *RedisStore {
	if len(cfg) > 0 {
		return redisratelimit.New(client, cfg...)
	}
	return redisratelimit.New(client, DefaultRedisStoreConfig)
}
