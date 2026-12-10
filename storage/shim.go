package storage

import redisstorage "github.com/alexferl/zerohttp-contrib/storage/redis"

// Client is the legacy name for the Redis leaf's Client interface.
type Client = redisstorage.Client

// RedisStorage is the legacy name for the Redis leaf's Storage type.
type RedisStorage = redisstorage.Storage

// RedisStorageConfig is the legacy name for the Redis leaf's Config type.
type RedisStorageConfig = redisstorage.Config

// NewRedisStorage creates a Redis-backed storage adapter.
func NewRedisStorage(client Client, cfg ...RedisStorageConfig) *RedisStorage {
	return redisstorage.New(client, cfg...)
}
