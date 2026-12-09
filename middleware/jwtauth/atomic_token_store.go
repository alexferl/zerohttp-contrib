package jwtauth

import (
	"context"
	"fmt"
	"time"

	"github.com/alexferl/zerohttp/middleware/jwtauth"
	"github.com/alexferl/zerohttp/storage"
)

const (
	consumeLockTTL       = 10 * time.Second
	consumeUnlockTimeout = 2 * time.Second
)

// consumeTimeout is a variable so tests can exercise lock expiry during an
// operation.
var consumeTimeout = 5 * time.Second

// AtomicTokenStore extends TokenStore with atomic refresh token consumption.
// It implements the zerohttp jwtauth.ConsumingStore interface.
//
// Use NewAtomicTokenStore when the storage backend implements storage.Locker,
// such as the Redis storage adapter in this repository. zerohttp's
// RefreshTokenHandler then uses Consume for single-use refresh rotation instead
// of the non-atomic IsRevoked and Revoke fallback.
//
// Validate, Generate, Revoke, IsRevoked, and Close come from the embedded
// TokenStore. Consume takes precedence when the store is passed to
// RefreshTokenHandler.
type AtomicTokenStore struct {
	*TokenStore
	locker storage.Locker
}

var _ jwtauth.ConsumingStore = (*AtomicTokenStore)(nil)

// NewAtomicTokenStore creates an AtomicTokenStore with the given configuration.
// It has the same requirements and defaults as NewTokenStore and additionally
// requires Storage to implement storage.Locker.
//
// Panics if KeySet is nil or empty, Storage is nil, or Storage does not
// implement storage.Locker.
func NewAtomicTokenStore(cfg Config) *AtomicTokenStore {
	store := NewTokenStore(cfg)

	locker, ok := cfg.Storage.(storage.Locker)
	if !ok {
		panic(fmt.Errorf("jwtauth: storage must implement storage.Locker for atomic token consumption, got %T", cfg.Storage))
	}

	return &AtomicTokenStore{
		TokenStore: store,
		locker:     locker,
	}
}

// Consume atomically checks and revokes the token and its session, and reports
// whether this caller performed the revocation.
//
// Claims without a usable token key or expiration return
// jwtauth.ErrTokenNotConsumable. If another caller holds the consume lock,
// Consume returns jwtauth.ErrConsumeInProgress so the handler can answer with
// a retryable status instead of reporting the token as revoked.
func (s *AtomicTokenStore) Consume(ctx context.Context, claims map[string]any) (bool, error) {
	key := s.config.TokenKeyFunc(claims)
	sid, _ := claims["sid"].(string)
	exp, hasExp := claimExpiration(claims)

	if !hasExp || (key == "" && sid == "") {
		return false, jwtauth.ErrTokenNotConsumable
	}

	ttl := time.Until(exp)
	if ttl <= 0 {
		return false, nil
	}

	lockKey := s.consumeLockKey(key, sid)

	// Detach from request cancellation so a disconnected client cannot leave
	// the consume lock held without completing the revocation.
	opCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), consumeTimeout)
	defer cancel()

	acquired, err := s.locker.Lock(opCtx, lockKey, consumeLockTTL)
	if err != nil {
		return false, fmt.Errorf("failed to lock token for consumption: %w", err)
	}
	if !acquired {
		return false, jwtauth.ErrConsumeInProgress
	}
	defer func() {
		// The operation timeout is shorter than the lock TTL. If it expired,
		// the lock may already belong to another caller, so let the TTL clean
		// it up instead of deleting someone else's lock.
		if opCtx.Err() != nil {
			return
		}
		unlockCtx, unlockCancel := context.WithTimeout(context.WithoutCancel(ctx), consumeUnlockTimeout)
		defer unlockCancel()
		_ = s.locker.Unlock(unlockCtx, lockKey)
	}()

	if sid != "" {
		revoked, err := s.adapter.IsSessionRevoked(opCtx, sid)
		if err != nil {
			return false, fmt.Errorf("failed to check session revocation: %w", err)
		}
		if revoked {
			return false, nil
		}
	}

	if key != "" {
		revoked, err := s.adapter.IsTokenRevoked(opCtx, key)
		if err != nil {
			return false, fmt.Errorf("failed to check token revocation: %w", err)
		}
		if revoked {
			return false, nil
		}
	}

	// IsRevoked checks the session first, so the session marker is
	// authoritative for sid-bearing claims. Writing the token marker too
	// would only create a partial-commit path if the second write failed.
	if sid != "" {
		if err := s.adapter.RevokeSession(opCtx, sid, ttl); err != nil {
			return false, fmt.Errorf("failed to revoke session: %w", err)
		}
	} else if key != "" {
		if err := s.adapter.RevokeToken(opCtx, key, ttl); err != nil {
			return false, fmt.Errorf("failed to revoke token: %w", err)
		}
	}

	return true, nil
}

// consumeLockKey serializes consumption per session when a sid is present, so
// concurrent refreshes in one session cannot both pass the revocation check.
func (s *AtomicTokenStore) consumeLockKey(key, sid string) string {
	if sid != "" {
		return s.adapter.sessionKey(sid) + ":consume-lock"
	}
	return s.adapter.tokenKey(key) + ":consume-lock"
}
