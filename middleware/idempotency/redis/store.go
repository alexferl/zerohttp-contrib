package idempotency

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/alexferl/zerohttp/middleware/idempotency"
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

// Client is the interface for Redis operations used by Store.
// This interface allows for mocking in tests and accepts:
//   - *redis.Client (single-node Redis)
//   - *redis.ClusterClient (Redis Cluster)
//   - redis.UniversalClient (abstract client for any Redis deployment)
type Client interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
	SetArgs(ctx context.Context, key string, value any, a redis.SetArgs) *redis.StatusCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	Eval(ctx context.Context, script string, keys []string, args ...any) *redis.Cmd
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

// Config configures the Store.
type Config struct {
	// KeyPrefix is the prefix for idempotency keys.
	// Default: ""
	KeyPrefix string

	// LockTTL is the TTL for distributed locks.
	// Default: 30s
	LockTTL time.Duration
}

// DefaultConfig is the default configuration for Store.
var DefaultConfig = Config{
	KeyPrefix: "",
	LockTTL:   30 * time.Second,
}

// Store implements idempotency.Store using Redis for distributed
// idempotency across multiple server instances.
type Store struct {
	client    Client
	keyPrefix string
	lockTTL   time.Duration
}

// redisRecord is a JSON-serializable representation of idempotency.Record.
type redisRecord struct {
	StatusCode int       `json:"status_code"`
	Headers    []string  `json:"headers"`
	Body       []byte    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

// New creates a new Redis-backed idempotency store.
// This allows idempotency to work across multiple server instances.
// The client can be *redis.Client, *redis.ClusterClient, redis.UniversalClient, or any type
// implementing the Client interface.
//
// Configuration is applied via variadic Config (allowing inline construction).
// If no config is provided, defaults are used.
// If multiple configs are provided, the first one is used.
func New(client Client, cfg ...Config) *Store {
	c := DefaultConfig
	if len(cfg) > 0 {
		userCfg := cfg[0]
		if userCfg.KeyPrefix != "" {
			c.KeyPrefix = userCfg.KeyPrefix
		}
		if userCfg.LockTTL != 0 {
			c.LockTTL = userCfg.LockTTL
		}
	}

	return &Store{
		client:    client,
		keyPrefix: c.KeyPrefix,
		lockTTL:   c.LockTTL,
	}
}

// makeKey creates a Redis key with optional prefix.
func (s *Store) makeKey(key string) string {
	if s.keyPrefix != "" {
		return s.keyPrefix + ":" + key
	}
	return key
}

// makeLockKey creates the lock key for a given idempotency key.
func (s *Store) makeLockKey(key string) string {
	return s.makeKey(key) + ":lock"
}

// Get retrieves a cached response by key from Redis.
// Returns the cached record, true if found, and any error.
// If not found, returns false and nil error.
func (s *Store) Get(ctx context.Context, key string) (idempotency.Record, bool, error) {
	data, err := s.client.Get(ctx, s.makeKey(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return idempotency.Record{}, false, nil
	}
	if err != nil {
		return idempotency.Record{}, false, err
	}

	var record redisRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return idempotency.Record{}, false, fmt.Errorf("failed to unmarshal idempotency record: %w", err)
	}

	return idempotency.Record{
		StatusCode: record.StatusCode,
		Headers:    record.Headers,
		Body:       record.Body,
		CreatedAt:  record.CreatedAt,
	}, true, nil
}

// Set stores a response in Redis with the given TTL.
// Returns an error if the operation fails.
func (s *Store) Set(ctx context.Context, key string, record idempotency.Record, ttl time.Duration) error {
	redisRecord := redisRecord{
		StatusCode: record.StatusCode,
		Headers:    record.Headers,
		Body:       record.Body,
		CreatedAt:  record.CreatedAt,
	}

	data, err := json.Marshal(redisRecord)
	if err != nil {
		return fmt.Errorf("failed to marshal idempotency record: %w", err)
	}

	return s.client.Set(ctx, s.makeKey(key), data, ttl).Err()
}

// Lock acquires an exclusive lease for the given key using Redis SET NX (set if
// not exists). It stores a unique token as the lock value and returns that
// token to the caller. The lease expires after the configured lockTTL to
// prevent deadlocks.
func (s *Store) Lock(ctx context.Context, key string) (storage.LockToken, bool, error) {
	token, err := newLockToken()
	if err != nil {
		return "", false, err
	}

	lockKey := s.makeLockKey(key)
	// Use SET NX to atomically set only if not exists
	_, err = s.client.SetArgs(ctx, lockKey, string(token), redis.SetArgs{
		Mode: "NX",
		TTL:  s.lockTTL,
	}).Result()
	if errors.Is(err, redis.Nil) {
		// Key already exists - lock not acquired
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return token, true, nil
}

// Unlock releases the lease for the given key only if token matches the value
// stored by Lock. It returns storage.ErrLockNotHeld when the token is stale,
// for example after the TTL expired and another request acquired the lock.
func (s *Store) Unlock(ctx context.Context, key string, token storage.LockToken) error {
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

// Close closes the Redis connection.
// Returns an error if the close operation fails.
func (s *Store) Close() error {
	return s.client.Close()
}
