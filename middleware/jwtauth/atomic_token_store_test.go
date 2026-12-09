package jwtauth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/alexferl/zerohttp/middleware/jwtauth"
	"github.com/alexferl/zerohttp/storage"
	"github.com/alexferl/zerohttp/zhtest"
)

// atomicTestStorage is a thread-safe in-memory storage with Locker support.
type atomicTestStorage struct {
	mu           sync.Mutex
	data         map[string][]byte
	locks        map[string]bool
	lockErr      error
	getErr       error
	setErr       error
	unlockCtxErr error
}

func newAtomicTestStorage() *atomicTestStorage {
	return &atomicTestStorage{
		data:  make(map[string][]byte),
		locks: make(map[string]bool),
	}
}

func (m *atomicTestStorage) Get(ctx context.Context, key string) ([]byte, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.getErr != nil {
		return nil, false, m.getErr
	}
	val, ok := m.data[key]
	return val, ok, nil
}

func (m *atomicTestStorage) Set(ctx context.Context, key string, val []byte, _ time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.setErr != nil {
		return m.setErr
	}
	m.data[key] = val
	return nil
}

func (m *atomicTestStorage) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func (m *atomicTestStorage) Close() error {
	return nil
}

func (m *atomicTestStorage) Lock(ctx context.Context, key string, _ time.Duration) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lockErr != nil {
		return false, m.lockErr
	}
	if m.locks[key] {
		return false, nil
	}
	m.locks[key] = true
	return true, nil
}

func (m *atomicTestStorage) Unlock(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unlockCtxErr = ctx.Err()
	if m.unlockCtxErr != nil {
		return m.unlockCtxErr
	}
	delete(m.locks, key)
	return nil
}

var (
	_ storage.Storage        = (*atomicTestStorage)(nil)
	_ storage.Locker         = (*atomicTestStorage)(nil)
	_ jwtauth.ConsumingStore = (*AtomicTokenStore)(nil)
)

func TestNewAtomicTokenStore(t *testing.T) {
	keySet := createTestKeySet(t)

	t.Run("valid configuration", func(t *testing.T) {
		store := NewAtomicTokenStore(Config{
			KeySet:  keySet,
			Storage: newAtomicTestStorage(),
		})
		zhtest.AssertNotNil(t, store)
	})

	t.Run("storage without locker panics", func(t *testing.T) {
		zhtest.AssertPanicContains(t, func() {
			NewAtomicTokenStore(Config{
				KeySet:  keySet,
				Storage: newTestStorage(),
			})
		}, "storage.Locker")
	})
}

func TestAtomicTokenStore_Consume(t *testing.T) {
	backend := newAtomicTestStorage()
	store := NewAtomicTokenStore(Config{
		KeySet:  createTestKeySet(t),
		Storage: backend,
	})
	ctx := context.Background()
	claims := map[string]any{
		"sub": "user123",
		"jti": "token-id",
		"sid": "session-id",
		"exp": float64(time.Now().Add(time.Hour).Unix()),
	}

	consumed, err := store.Consume(ctx, claims)
	zhtest.AssertNoError(t, err)
	zhtest.AssertTrue(t, consumed)

	consumed, err = store.Consume(ctx, claims)
	zhtest.AssertNoError(t, err)
	zhtest.AssertFalse(t, consumed)

	revoked, err := store.IsRevoked(ctx, claims)
	zhtest.AssertNoError(t, err)
	zhtest.AssertTrue(t, revoked)

	zhtest.AssertTrue(t, backend.data["jwt:token:user123:token-id"] != nil)
	zhtest.AssertTrue(t, backend.data["jwt:session:session-id"] != nil)
}

func TestAtomicTokenStore_ConsumeAlreadyRevoked(t *testing.T) {
	store := NewAtomicTokenStore(Config{
		KeySet:  createTestKeySet(t),
		Storage: newAtomicTestStorage(),
	})
	ctx := context.Background()
	claims := map[string]any{
		"sub": "user123",
		"jti": "token-id",
		"exp": float64(time.Now().Add(time.Hour).Unix()),
	}

	zhtest.AssertNoError(t, store.Revoke(ctx, claims))

	consumed, err := store.Consume(ctx, claims)
	zhtest.AssertNoError(t, err)
	zhtest.AssertFalse(t, consumed)
}

func TestAtomicTokenStore_ConsumeConcurrent(t *testing.T) {
	store := NewAtomicTokenStore(Config{
		KeySet:  createTestKeySet(t),
		Storage: newAtomicTestStorage(),
	})
	claims := map[string]any{
		"sub": "user123",
		"jti": "token-id",
		"sid": "session-id",
		"exp": float64(time.Now().Add(time.Hour).Unix()),
	}

	const callers = 20
	var wg sync.WaitGroup
	results := make(chan bool, callers)
	for range callers {
		wg.Go(func() {
			consumed, err := store.Consume(context.Background(), claims)
			if err != nil && !errors.Is(err, jwtauth.ErrConsumeInProgress) {
				t.Errorf("Consume: %v", err)
			}
			results <- consumed
		})
	}
	wg.Wait()
	close(results)

	winners := 0
	for consumed := range results {
		if consumed {
			winners++
		}
	}
	zhtest.AssertEqual(t, 1, winners)
}

func TestAtomicTokenStore_ConsumeIncompleteClaims(t *testing.T) {
	exp := float64(time.Now().Add(time.Hour).Unix())

	t.Run("missing exp", func(t *testing.T) {
		store := NewAtomicTokenStore(Config{
			KeySet:  createTestKeySet(t),
			Storage: newAtomicTestStorage(),
		})

		consumed, err := store.Consume(context.Background(), map[string]any{
			"sub": "user123",
			"jti": "token-id",
		})
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertTrue(t, errors.Is(err, jwtauth.ErrTokenNotConsumable))
	})

	t.Run("expired exp", func(t *testing.T) {
		store := NewAtomicTokenStore(Config{
			KeySet:  createTestKeySet(t),
			Storage: newAtomicTestStorage(),
		})

		consumed, err := store.Consume(context.Background(), map[string]any{
			"sub": "user123",
			"jti": "token-id",
			"exp": float64(time.Now().Add(-time.Minute).Unix()),
		})
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertTrue(t, errors.Is(err, jwtauth.ErrTokenNotConsumable))
	})

	t.Run("empty key and sid", func(t *testing.T) {
		store := NewAtomicTokenStore(Config{
			KeySet:       createTestKeySet(t),
			Storage:      newAtomicTestStorage(),
			TokenKeyFunc: func(map[string]any) string { return "" },
		})

		consumed, err := store.Consume(context.Background(), map[string]any{
			"sub": "user123",
			"exp": exp,
		})
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertTrue(t, errors.Is(err, jwtauth.ErrTokenNotConsumable))
	})
}

func TestAtomicTokenStore_ConsumeSessionOnly(t *testing.T) {
	backend := newAtomicTestStorage()
	store := NewAtomicTokenStore(Config{
		KeySet:       createTestKeySet(t),
		Storage:      backend,
		TokenKeyFunc: func(map[string]any) string { return "" },
	})
	claims := map[string]any{
		"sub": "user123",
		"sid": "session-id",
		"exp": float64(time.Now().Add(time.Hour).Unix()),
	}

	consumed, err := store.Consume(context.Background(), claims)
	zhtest.AssertNoError(t, err)
	zhtest.AssertTrue(t, consumed)
	zhtest.AssertTrue(t, backend.data["jwt:session:session-id"] != nil)
}

func TestAtomicTokenStore_ConsumeLockInProgress(t *testing.T) {
	backend := newAtomicTestStorage()
	store := NewAtomicTokenStore(Config{
		KeySet:  createTestKeySet(t),
		Storage: backend,
	})
	claims := map[string]any{
		"sub": "user123",
		"jti": "token-id",
		"sid": "session-id",
		"exp": float64(time.Now().Add(time.Hour).Unix()),
	}

	backend.locks[store.adapter.sessionKey("session-id")+":consume-lock"] = true

	consumed, err := store.Consume(context.Background(), claims)
	zhtest.AssertFalse(t, consumed)
	zhtest.AssertTrue(t, errors.Is(err, jwtauth.ErrConsumeInProgress))
}

func TestAtomicTokenStore_ConsumeErrors(t *testing.T) {
	exp := float64(time.Now().Add(time.Hour).Unix())
	claims := map[string]any{
		"sub": "user123",
		"jti": "token-id",
		"sid": "session-id",
		"exp": exp,
	}

	t.Run("lock error", func(t *testing.T) {
		backend := newAtomicTestStorage()
		backend.lockErr = errors.New("lock unavailable")
		store := NewAtomicTokenStore(Config{KeySet: createTestKeySet(t), Storage: backend})

		consumed, err := store.Consume(context.Background(), claims)
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertErrorContains(t, err, "failed to lock token for consumption")
	})

	t.Run("session check error", func(t *testing.T) {
		backend := newAtomicTestStorage()
		backend.getErr = errors.New("read unavailable")
		store := NewAtomicTokenStore(Config{KeySet: createTestKeySet(t), Storage: backend})

		consumed, err := store.Consume(context.Background(), claims)
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertErrorContains(t, err, "failed to check session revocation")
	})

	t.Run("token check error", func(t *testing.T) {
		backend := newAtomicTestStorage()
		backend.getErr = errors.New("read unavailable")
		store := NewAtomicTokenStore(Config{KeySet: createTestKeySet(t), Storage: backend})
		noSession := map[string]any{
			"sub": "user123",
			"jti": "token-id",
			"exp": exp,
		}

		consumed, err := store.Consume(context.Background(), noSession)
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertErrorContains(t, err, "failed to check token revocation")
	})

	t.Run("token revoke error", func(t *testing.T) {
		backend := newAtomicTestStorage()
		backend.setErr = errors.New("write unavailable")
		store := NewAtomicTokenStore(Config{KeySet: createTestKeySet(t), Storage: backend})
		noSession := map[string]any{
			"sub": "user123",
			"jti": "token-id",
			"exp": exp,
		}

		consumed, err := store.Consume(context.Background(), noSession)
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertErrorContains(t, err, "failed to revoke token")
	})

	t.Run("session revoke error", func(t *testing.T) {
		backend := newAtomicTestStorage()
		backend.setErr = errors.New("write unavailable")
		store := NewAtomicTokenStore(Config{
			KeySet:       createTestKeySet(t),
			Storage:      backend,
			TokenKeyFunc: func(map[string]any) string { return "" },
		})

		consumed, err := store.Consume(context.Background(), claims)
		zhtest.AssertFalse(t, consumed)
		zhtest.AssertErrorContains(t, err, "failed to revoke session")
	})
}

func TestAtomicTokenStore_ConsumeDetachesFromCanceledContext(t *testing.T) {
	backend := newAtomicTestStorage()
	store := NewAtomicTokenStore(Config{
		KeySet:  createTestKeySet(t),
		Storage: backend,
	})
	claims := map[string]any{
		"sub": "user123",
		"jti": "token-id",
		"sid": "session-id",
		"exp": float64(time.Now().Add(time.Hour).Unix()),
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	consumed, err := store.Consume(ctx, claims)
	zhtest.AssertNoError(t, err)
	zhtest.AssertTrue(t, consumed)

	backend.mu.Lock()
	unlockErr := backend.unlockCtxErr
	backend.mu.Unlock()
	zhtest.AssertNoError(t, unlockErr)
}
