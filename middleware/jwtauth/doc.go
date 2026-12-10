// Package jwtauth provides JWT authentication middleware for zerohttp.
//
// This middleware handles JWT token validation and extraction,
// supporting various JWT signing algorithms and key management strategies.
// It integrates with storage.Storage for token revocation.
//
// Features:
//   - JWT token validation (RS256, HS256, ES256, EdDSA, etc.)
//   - JWK/JWKS key fetching and caching
//   - kid-based key selection for key rotation
//   - Independent expiration and not-before validation
//   - Token revocation support using storage.Storage interface
//   - Atomic single-use refresh token rotation with storage.Locker
//   - Configurable token extraction from headers, cookies, or query params
//
// Storage Pattern:
//
// This package follows the same storage pattern as cache and idempotency middlewares.
// You provide a storage.Storage implementation (from github.com/alexferl/zerohttp/storage),
// and it's wrapped internally by StorageAdapter for revocation operations.
//
// Available storage implementations:
//   - zstorage.RedisStorage - Redis-backed storage (production)
//   - Custom implementations of storage.Storage (e.g. an in-memory stub for tests)
//
// Example usage with Redis:
//
//	import (
//	    "github.com/alexferl/zerohttp-contrib/middleware/jwtauth"
//	    zstorage "github.com/alexferl/zerohttp-contrib/storage"
//	    "github.com/redis/go-redis/v9"
//	    "github.com/lestrrat-go/jwx/v3/jwk"
//	)
//
//	// Create key set
//	rawKey := []byte("your-secret-key-at-least-32-bytes-long!")
//	key, _ := jwk.Import(rawKey)
//	keySet := jwk.NewSet()
//	keySet.AddKey(key)
//
//	// Create Redis storage
//	redisClient := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
//	storage := zstorage.NewRedisStorage(redisClient, zstorage.RedisStorageConfig{
//	    KeyPrefix: "myapp:",
//	})
//
//	// Create token store. Redis implements storage.Locker, so the atomic
//	// store makes refresh token rotation single-use.
//	cfg := jwtauth.Config{
//	    KeySet:  keySet,
//	    Storage: storage,
//	}
//	tokenStore := jwtauth.NewAtomicTokenStore(cfg)
//
//	// Use with zerohttp
//	jwtCfg := zjwtauth.Config{
//	    Store: tokenStore,
//	}
//	app.Use(zjwtauth.New(jwtCfg))
//
// NewAtomicTokenStore requires the storage to implement storage.Locker. Use
// NewTokenStore for backends that cannot provide atomic locking.
//
// When a token carries a sid, Consume revokes that session for the remaining
// lifetime of the presented token. Tokens that must be revoked together should
// share the same lifetime, and revocation should use the longest-lived token
// in the session. Preserving sid across refresh rotation makes the new token
// inherit the session revocation.
//
// Example usage with a custom storage.Storage implementation:
//
//	cfg := jwtauth.Config{
//	    KeySet:  keySet,
//	    Storage: myStorage,
//	}
//	tokenStore := jwtauth.NewTokenStore(cfg)
//
// Installation:
//
//	go get github.com/alexferl/zerohttp-contrib/middleware/jwtauth
//
// This package uses lestrrat-go/jwx for JWT processing.
// See https://github.com/lestrrat-go/jwx for more information.
package jwtauth

// TODO(v2): remove the duplicated jwx implementation in this module. The
// canonical implementation lives in middleware/jwtauth/jwx; this module will
// forward to it in a v1 compatibility release and can be dropped in v2.
