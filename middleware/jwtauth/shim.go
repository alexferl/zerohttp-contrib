package jwtauth

import (
	"github.com/alexferl/zerohttp/storage"

	jwxjwtauth "github.com/alexferl/zerohttp-contrib/middleware/jwtauth/jwx"
)

// Config is the legacy name for the jwx leaf's Config type.
type Config = jwxjwtauth.Config

// TokenStore is the legacy name for the jwx leaf's TokenStore type.
type TokenStore = jwxjwtauth.TokenStore

// AtomicTokenStore is the legacy name for the jwx leaf's AtomicTokenStore
// type.
type AtomicTokenStore = jwxjwtauth.AtomicTokenStore

// StorageAdapter is the legacy name for the jwx leaf's StorageAdapter type.
type StorageAdapter = jwxjwtauth.StorageAdapter

// StorageAdapterConfig is the legacy name for the jwx leaf's
// StorageAdapterConfig type.
type StorageAdapterConfig = jwxjwtauth.StorageAdapterConfig

// DefaultStorageAdapterConfig is the default storage adapter configuration.
var DefaultStorageAdapterConfig = jwxjwtauth.DefaultStorageAdapterConfig

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return jwxjwtauth.DefaultConfig()
}

// NewTokenStore creates a new TokenStore with the given configuration.
func NewTokenStore(cfg Config) *TokenStore {
	return jwxjwtauth.NewTokenStore(cfg)
}

// NewAtomicTokenStore creates an AtomicTokenStore with the given
// configuration.
func NewAtomicTokenStore(cfg Config) *AtomicTokenStore {
	return jwxjwtauth.NewAtomicTokenStore(cfg)
}

// NewStorageAdapter creates a StorageAdapter from a storage.Storage backend.
func NewStorageAdapter(s storage.Storage, cfg ...StorageAdapterConfig) *StorageAdapter {
	c := DefaultStorageAdapterConfig
	if len(cfg) > 0 && cfg[0].KeyPrefix != "" {
		c.KeyPrefix = cfg[0].KeyPrefix
	}
	return jwxjwtauth.NewStorageAdapter(s, c)
}
