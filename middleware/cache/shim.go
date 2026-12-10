package cache

import rediscache "github.com/alexferl/zerohttp-contrib/middleware/cache/redis"

// RedisClient is the legacy name for the Redis leaf's Client interface.
type RedisClient = rediscache.Client

// RedisStoreConfig is the legacy name for the Redis leaf's Config type.
type RedisStoreConfig = rediscache.Config

// DefaultRedisStoreConfig is the default store configuration.
var DefaultRedisStoreConfig = rediscache.DefaultConfig

// RedisStore is the legacy name for the Redis leaf's Store type.
type RedisStore = rediscache.Store

// NewRedisStore creates a Redis-backed cache store.
func NewRedisStore(client RedisClient, cfg ...RedisStoreConfig) *RedisStore {
	if len(cfg) > 0 {
		return rediscache.New(client, cfg...)
	}
	return rediscache.New(client, DefaultRedisStoreConfig)
}
