package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/alexferl/zerohttp/storage"
	"github.com/redis/go-redis/v9"
)

// releaseLockScript deletes a lock key only when it still holds the caller's
// token. It makes Unlock a compare-and-delete, so a lease that expired while
// its holder was running cannot release a lock now owned by another caller.
const releaseLockScript = `
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
end
return 0
`

// Client is the minimal interface for Redis operations used by Storage.
// This interface accepts:
//   - *redis.Client (single-node Redis)
//   - *redis.ClusterClient (Redis Cluster)
//   - redis.UniversalClient (abstract client for any Redis deployment)
//   - Custom mocks for testing
type Client interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
	SetArgs(ctx context.Context, key string, value any, a redis.SetArgs) *redis.StatusCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	Eval(ctx context.Context, script string, keys []string, args ...any) *redis.Cmd
	TTL(ctx context.Context, key string) *redis.DurationCmd
	Close() error
}

// newLockToken returns an opaque token that identifies a lock lease.
func newLockToken() (storage.LockToken, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("generate lock token: %w", err)
	}
	return storage.LockToken(hex.EncodeToString(buf[:])), nil
}

// Storage implements storage.Storage using Redis as the backend.
// It provides a generic key-value storage layer that can be used as a
// building block for custom Store implementations.
//
// Storage also implements:
//   - storage.Locker (Lock/Unlock for distributed locking)
//   - storage.Inspector (TTL for key introspection)
//
// The client can be *redis.Client, *redis.ClusterClient, redis.UniversalClient,
// or any type implementing the Client interface.
type Storage struct {
	client    Client
	keyPrefix string
	lockTTL   time.Duration
}

// Config configures a Storage.
type Config struct {
	// KeyPrefix is prepended to all keys. Optional.
	KeyPrefix string
	// LockTTL is the default TTL for distributed locks. Defaults to 30 seconds.
	LockTTL time.Duration
}

// New creates a new Redis-backed storage adapter.
// The client can be *redis.Client, *redis.ClusterClient, redis.UniversalClient,
// or any type implementing the Client interface.
// Config is passed as variadic struct (allowing inline construction).
func New(client Client, cfg ...Config) *Storage {
	s := &Storage{
		client:  client,
		lockTTL: 30 * time.Second, // Default lock TTL
	}

	if len(cfg) > 0 {
		c := cfg[0]
		s.keyPrefix = c.KeyPrefix
		if c.LockTTL > 0 {
			s.lockTTL = c.LockTTL
		}
	}

	return s
}

// makeKey creates a Redis key with optional prefix.
func (s *Storage) makeKey(key string) string {
	if s.keyPrefix != "" {
		return s.keyPrefix + key
	}
	return key
}

// makeLockKey creates the lock key for a given storage key.
func (s *Storage) makeLockKey(key string) string {
	return s.makeKey(key) + ":lock"
}

// Get retrieves a value by key from Redis.
// Returns the value, true if found, and any error.
// If not found, returns nil, false, nil error.
func (s *Storage) Get(ctx context.Context, key string) ([]byte, bool, error) {
	data, err := s.client.Get(ctx, s.makeKey(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

// Set stores a value with the given TTL.
// Returns an error if the operation fails.
func (s *Storage) Set(ctx context.Context, key string, val []byte, ttl time.Duration) error {
	return s.client.Set(ctx, s.makeKey(key), val, ttl).Err()
}

// Delete removes a key from Redis.
// Returns an error if the operation fails.
func (s *Storage) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, s.makeKey(key)).Err()
}

// Lock acquires an exclusive lease for the given key using Redis SET NX. It
// stores a unique token as the lock value and returns that token to the caller.
// A non-positive ttl uses the configured LockTTL (default 30 seconds).
// This implements the storage.Locker interface.
func (s *Storage) Lock(ctx context.Context, key string, ttl time.Duration) (storage.LockToken, bool, error) {
	if ttl <= 0 {
		ttl = s.lockTTL
	}

	token, err := newLockToken()
	if err != nil {
		return "", false, err
	}

	lockKey := s.makeLockKey(key)
	_, err = s.client.SetArgs(ctx, lockKey, string(token), redis.SetArgs{
		Mode: "NX",
		TTL:  ttl,
	}).Result()
	if errors.Is(err, redis.Nil) {
		// Key already exists - lock not acquired
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	// Lock acquired
	return token, true, nil
}

// Unlock releases the lease for the given key only if token matches the value
// stored by Lock. It returns storage.ErrLockNotHeld when the token is stale,
// for example after the TTL expired and another caller acquired the lock.
// This implements the storage.Locker interface.
func (s *Storage) Unlock(ctx context.Context, key string, token storage.LockToken) error {
	lockKey := s.makeLockKey(key)
	released, err := s.client.Eval(ctx, releaseLockScript, []string{lockKey}, string(token)).Int64()
	if err != nil {
		return err
	}
	if released == 0 {
		return storage.ErrLockNotHeld
	}
	return nil
}

// TTL returns the remaining time-to-live for a key.
// Returns 0 if the key does not exist or has no TTL.
// This implements the storage.Inspector interface.
func (s *Storage) TTL(ctx context.Context, key string) (time.Duration, error) {
	ttl, err := s.client.TTL(ctx, s.makeKey(key)).Result()
	if err != nil {
		return 0, err
	}
	// Redis returns -1 for keys that exist but have no TTL, -2 for non-existent keys
	if ttl < 0 {
		return 0, nil
	}
	return ttl, nil
}

// Close releases resources associated with the storage.
// Returns an error if the close operation fails.
func (s *Storage) Close() error {
	return s.client.Close()
}

// compile-time interface checks
var (
	_ storage.Storage   = (*Storage)(nil)
	_ storage.Locker    = (*Storage)(nil)
	_ storage.Inspector = (*Storage)(nil)
)
