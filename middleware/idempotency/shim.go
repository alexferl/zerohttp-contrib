package idempotency

import redisidempotency "github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis"

// RedisClient is the legacy name for the Redis leaf's Client interface.
type RedisClient = redisidempotency.Client

// RedisStoreConfig is the legacy name for the Redis leaf's Config type.
type RedisStoreConfig = redisidempotency.Config

// DefaultRedisStoreConfig is the default store configuration.
var DefaultRedisStoreConfig = redisidempotency.DefaultConfig

// RedisStore is the legacy name for the Redis leaf's Store type.
type RedisStore = redisidempotency.Store

// NewRedisStore creates a Redis-backed idempotency store.
func NewRedisStore(client RedisClient, cfg ...RedisStoreConfig) *RedisStore {
	if len(cfg) > 0 {
		return redisidempotency.New(client, cfg...)
	}
	return redisidempotency.New(client, DefaultRedisStoreConfig)
}
