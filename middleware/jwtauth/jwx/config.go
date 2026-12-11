package jwtauth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"

	"github.com/alexferl/zerohttp/storage"
)

// Config configures the JWT authentication middleware.
//
// This provides a high-level configuration for the jwx-based JWT middleware.
// For most use cases, you only need to provide:
//   - KeySet: The JWK set containing keys for validation (and optionally signing)
//   - Storage: The storage implementation for token revocation
//
// Example usage:
//
//	cfg := jwtauth.Config{
//	    KeySet:  keySet,       // From jwk.Fetch() or jwk.Import()
//	    Storage: redisStorage, // See the package docs for the Redis adapter
//	}
//	store := jwtauth.NewTokenStore(cfg)
type Config struct {
	// KeySet is the JWK set used for token validation and signing.
	// Required. Use jwk.Fetch() to load from a JWKS endpoint,
	// or jwk.Import() to create from a raw key.
	//
	// Example:
	//   keySet, _ := jwk.Fetch(ctx, "https://auth.example.com/.well-known/jwks.json")
	//   // or
	//   key, _ := jwk.Import([]byte("secret"))
	//   keySet := jwk.NewSet()
	//   keySet.AddKey(key)
	KeySet jwk.Set

	// Storage is the storage backend for token revocation.
	// Required. Use redisstorage.New() for production, or any
	// implementation of the storage.Storage interface (e.g. an in-memory
	// stub for tests). The storage is wrapped internally by StorageAdapter.
	//
	// Use NewAtomicTokenStore for single-use refresh token rotation. It
	// requires the storage to implement storage.Locker.
	Storage storage.Storage

	// Algorithm specifies the JWT signing algorithm.
	// Default: jwa.HS256() (for symmetric keys)
	// Common values: HS256, HS384, HS512, RS256, RS384, RS512, ES256, ES384, ES512, EdDSA
	Algorithm jwa.SignatureAlgorithm

	// Issuer is the expected issuer (iss claim).
	// Only enforced when ValidateIssuer is true.
	// Optional.
	Issuer string

	// Audience is the expected audience (aud claim).
	// Only enforced when ValidateAudience is true.
	// Optional.
	Audience string

	// RequiredClaims are claims that MUST be present in the token.
	// Validation fails if any are missing.
	// Default: [] (no required claims)
	RequiredClaims []string

	// ValidateIssuer enables issuer validation.
	// Only applies if Issuer is set.
	ValidateIssuer bool

	// ValidateAudience enables audience validation.
	// Only applies if Audience is set.
	ValidateAudience bool

	// ValidateExpiration is deprecated and ignored. Expiration is validated by
	// default; use DisableExpirationValidation to turn it off.
	ValidateExpiration bool

	// ValidateNotBefore is deprecated and ignored. "Not before" is validated by
	// default; use DisableNotBeforeValidation to turn it off.
	ValidateNotBefore bool

	// DisableExpirationValidation turns off expiration validation.
	// Default: false (expiration is validated)
	DisableExpirationValidation bool

	// DisableNotBeforeValidation turns off "not before" validation.
	// Default: false ("not before" is validated)
	DisableNotBeforeValidation bool

	// RevocationTTL bounds a revocation marker when the token has no usable
	// exp claim. Tokens with an exp claim are revoked for their remaining
	// lifetime, and already-expired tokens are not stored. This also covers
	// sessions revoked with claims that have no exp.
	// Default: 7 days (the core refresh token default)
	RevocationTTL time.Duration

	// TokenKeyFunc generates the storage key for a token from its claims.
	// Default uses the following precedence:
	//
	//  1. "sub:jti", preferred, JWT ID (RFC 7519 §4.1.7)
	//  2. "sub:sid", fallback if jti is absent, session ID claim
	//  3. "sub:exp", last resort; collision-prone for tokens issued within the same second
	//
	// Override this if your tokens use a different unique identifier scheme.
	//
	// Example:
	//
	//	TokenKeyFunc: func(claims map[string]any) string {
	//	    jti, _ := claims["jti"].(string)
	//	    sub, _ := claims["sub"].(string)
	//	    return sub + ":" + jti
	//	}
	TokenKeyFunc func(claims map[string]any) string

	// KeySelector selects the key to use for signing or validation.
	//
	// kid is the "kid" (key ID) from the JWS header of the token being
	// validated. It is empty when the token has no kid, and also when a token
	// is being generated (there is no token yet). The default selects the key
	// whose kid matches, falling back to the first key in the set when kid is
	// empty.
	//
	// Customize this for multi-key scenarios, e.g. to choose a signing key per
	// tenant or to prefer a particular algorithm:
	//
	//	KeySelector: func(keySet jwk.Set, kid string) (jwk.Key, error) {
	//	    if kid != "" {
	//	        if key, ok := keySet.LookupKeyID(kid); ok {
	//	            return key, nil
	//	        }
	//	    }
	//	    key, ok := keySet.Key(0)
	//	    if !ok {
	//	        return nil, errors.New("key set is empty")
	//	    }
	//	    return key, nil
	//	}
	KeySelector func(keySet jwk.Set, kid string) (jwk.Key, error)
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		Algorithm:          jwa.HS256(),
		ValidateExpiration: true,
		ValidateNotBefore:  true,
		RevocationTTL:      7 * 24 * time.Hour,
		TokenKeyFunc:       defaultTokenKeyFunc,
		KeySelector:        defaultKeySelector,
	}
}

// defaultTokenKeyFunc generates a storage key from JWT claims using
// "sub:jti", falling back to "sub:sid", then "sub:exp".
func defaultTokenKeyFunc(claims map[string]any) string {
	sub, _ := claims["sub"].(string)

	if jti, ok := claims["jti"].(string); ok && jti != "" {
		return sub + ":" + jti
	}

	// fallback: jti missing, use sid
	if sid, ok := claims["sid"].(string); ok && sid != "" {
		return sub + ":" + sid
	}

	// last resort: exp (collision-prone but better than panicking). Return an
	// empty key when there is no usable expiration so callers treat the token
	// as non-consumable instead of collapsing tokens onto "sub:0".
	exp, ok := claimExpiration(claims)
	if !ok {
		return ""
	}
	return sub + ":" + strconv.FormatInt(exp.Unix(), 10)
}

// defaultKeySelector selects the key matching kid, or the first key in the set
// when the token has no kid.
func defaultKeySelector(keySet jwk.Set, kid string) (jwk.Key, error) {
	if keySet.Len() == 0 {
		return nil, errNoKeys
	}

	if kid != "" {
		key, ok := keySet.LookupKeyID(kid)
		if !ok {
			return nil, fmt.Errorf("%w: %q", errKeyNotFound, kid)
		}
		return key, nil
	}

	key, ok := keySet.Key(0)
	if !ok {
		return nil, errKeyNotFound
	}
	return key, nil
}
