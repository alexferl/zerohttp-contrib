package jwtauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jws"
	"github.com/lestrrat-go/jwx/v3/jwt"

	"github.com/alexferl/zerohttp/middleware/jwtauth"
)

var (
	// errNoKeys is returned when the key set is empty.
	errNoKeys = errors.New("key set contains no keys")

	// errKeyNotFound is returned when a key cannot be found in the set.
	errKeyNotFound = errors.New("key not found in key set")

	// errMissingKeySet is returned when KeySet is not provided.
	errMissingKeySet = errors.New("key set is required")

	// errMissingStorage is returned when Storage is not provided.
	errMissingStorage = errors.New("storage is required")

	// errInvalidIssuer is returned when the issuer claim doesn't match.
	errInvalidIssuer = errors.New("invalid issuer")

	// errInvalidAudience is returned when the audience claim doesn't match.
	errInvalidAudience = errors.New("invalid audience")

	// errTokenExpired is returned when the token's expiration time has passed.
	errTokenExpired = errors.New("token is expired")

	// errMissingExpiration is returned when expiration validation is enabled
	// and the token or generated claims have no exp claim.
	errMissingExpiration = errors.New("token is missing exp claim")

	// errMissingRequiredClaim is returned when a configured required claim is
	// absent from the token.
	errMissingRequiredClaim = errors.New("token is missing a required claim")

	// errTokenNotYetValid is returned when the token's not-before time is in the future.
	errTokenNotYetValid = errors.New("token is not valid yet")

	// errNoSignature is returned when a JWS contains no signatures.
	errNoSignature = errors.New("token contains no signatures")
)

// TokenStore implements the zerohttp jwtauth.Store interface using
// github.com/lestrrat-go/jwx/v3 for JWT operations.
//
// This implementation supports multiple signing algorithms (HS256, RS256, ES256, EdDSA)
// and provides pluggable storage for token revocation.
//
// Example usage:
//
//	// Create a key set
//
// rawKey := []byte("your-secret-key-at-least-32-bytes-long!")
// key, _ := jwk.Import(rawKey)
// keySet := jwk.NewSet()
// keySet.AddKey(key)
//
// // Create storage (Redis in production, or any storage.Storage implementation)
// storage := redisstorage.New(redisClient)
//
// // Create the token store
//
//	cfg := jwtauth.Config{
//		    KeySet:  keySet,
//		    Storage: storage,
//		}
//		store := jwtauth.NewTokenStore(cfg)
//
// // Use with zerohttp
//
//	// import zjwtauth "github.com/alexferl/zerohttp/middleware/jwtauth"
//	jwtCfg := zjwtauth.Config{
//	    Store: store,
//	}
//
// app.Use(zjwtauth.New(jwtCfg))
type TokenStore struct {
	config  Config
	adapter *StorageAdapter
}

// NewTokenStore creates a new TokenStore with the given configuration.
//
// Required config fields:
//   - KeySet: A jwk.Set containing at least one key
//   - Storage: A storage.Storage implementation for token revocation
//
// Other fields will use sensible defaults if not provided.
//
// Panic if KeySet is nil or empty, or if Storage is nil.
func NewTokenStore(cfg Config) *TokenStore {
	if cfg.KeySet == nil {
		panic(errMissingKeySet)
	}

	if cfg.KeySet.Len() == 0 {
		panic(errNoKeys)
	}

	if cfg.Storage == nil {
		panic(errMissingStorage)
	}

	// Apply defaults
	if cfg.Algorithm.String() == "" {
		cfg.Algorithm = jwa.HS256()
	}
	if cfg.TokenKeyFunc == nil {
		cfg.TokenKeyFunc = defaultTokenKeyFunc
	}
	if cfg.KeySelector == nil {
		cfg.KeySelector = defaultKeySelector
	}
	if cfg.RevocationTTL <= 0 {
		cfg.RevocationTTL = DefaultConfig().RevocationTTL
	}
	// Expiration and not-before are validated by default. The legacy bool
	// fields cannot express "unset", so the Disable* fields are the opt-out.
	cfg.ValidateExpiration = !cfg.DisableExpirationValidation
	cfg.ValidateNotBefore = !cfg.DisableNotBeforeValidation

	return &TokenStore{
		config:  cfg,
		adapter: NewStorageAdapter(cfg.Storage),
	}
}

// Validate parses and validates a JWT token, returning the claims as map[string]any.
//
// This method implements the jwtauth.Store interface for zerohttp.
// It performs the following validations:
//   - Signature verification
//   - Expiration check (if enabled in config); tokens without exp are rejected
//   - Not-before check (if enabled in config)
//   - Issuer validation (if configured)
//   - Audience validation (if configured)
//   - RequiredClaims presence (if configured)
//
// The returned claims are normalized to map[string]any for maximum compatibility
// with the zerohttp middleware.
func (s *TokenStore) Validate(_ context.Context, tokenString string) (jwtauth.JWTClaims, error) {
	// Read the kid from the JWS header first so KeySelector can choose the
	// right key (e.g. during key rotation) before the signature is verified.
	kid, err := keyIDFromToken(tokenString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse token header: %w", err)
	}

	jwkKey, err := s.config.KeySelector(s.config.KeySet, kid)
	if err != nil {
		return nil, err
	}

	// Disable jwx's built-in claim validation: it checks exp and nbf together,
	// which would make ValidateExpiration and ValidateNotBefore impossible to
	// configure independently. The checks below apply each one on its own.
	token, err := jwt.ParseString(
		tokenString,
		jwt.WithKey(s.config.Algorithm, jwkKey),
		jwt.WithValidate(false),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if err := s.validateTimes(token); err != nil {
		return nil, err
	}

	// Validate issuer if configured
	if s.config.ValidateIssuer && s.config.Issuer != "" {
		if iss, ok := token.Issuer(); !ok || iss != s.config.Issuer {
			return nil, errInvalidIssuer
		}
	}

	// Validate audience if configured
	if s.config.ValidateAudience && s.config.Audience != "" {
		aud, ok := token.Audience()
		if !ok {
			return nil, errInvalidAudience
		}
		found := false
		for _, a := range aud {
			if a == s.config.Audience {
				found = true
				break
			}
		}
		if !found {
			return nil, errInvalidAudience
		}
	}

	// Convert token to map[string]any
	claims := tokenToMap(token)
	for _, required := range s.config.RequiredClaims {
		if _, ok := claims[required]; !ok {
			return nil, fmt.Errorf("%w: %s", errMissingRequiredClaim, required)
		}
	}
	return claims, nil
}

// Generate creates a new signed JWT token for the given claims.
//
// This method implements the jwtauth.Store interface for zerohttp.
// It automatically handles:
//   - Setting the token type claim ("type": "refresh" for refresh tokens)
//   - Setting exp from the TTL, or preserving an exp already in the claims
//   - Rejecting claims that would produce a token without exp
//   - Adding issued-at timestamp
//   - Adding issuer and audience if configured
//
// The claims parameter can be map[string]any, jwtauth.HS256Claims, or another
// string-keyed map such as a custom claims type.
func (s *TokenStore) Generate(_ context.Context, claims jwtauth.JWTClaims, tokenType jwtauth.TokenType, ttl time.Duration) (string, error) {
	builder := jwt.NewBuilder()

	// Extract map claims and add to builder
	claimMap, err := normalizeClaims(claims)
	if err != nil {
		return "", fmt.Errorf("failed to normalize claims: %w", err)
	}

	hasExpiration := false

	// Set standard claims from the map
	for k, v := range claimMap {
		switch k {
		case "sub":
			if s, ok := v.(string); ok {
				builder.Subject(s)
			}
		case "iss":
			if s, ok := v.(string); ok {
				builder.Issuer(s)
			}
		case "aud":
			switch aud := v.(type) {
			case string:
				builder.Audience([]string{aud})
			case []string:
				builder.Audience(aud)
			case []interface{}:
				audiences := make([]string, 0, len(aud))
				for _, a := range aud {
					if s, ok := a.(string); ok {
						audiences = append(audiences, s)
					}
				}
				builder.Audience(audiences)
			}
		case "iat":
			switch t := v.(type) {
			case int64:
				builder.IssuedAt(time.Unix(t, 0))
			case float64:
				builder.IssuedAt(time.Unix(int64(t), 0))
			case time.Time:
				builder.IssuedAt(t)
			}
		case "nbf":
			switch t := v.(type) {
			case int64:
				builder.NotBefore(time.Unix(t, 0))
			case float64:
				builder.NotBefore(time.Unix(int64(t), 0))
			case time.Time:
				builder.NotBefore(t)
			}
		case "exp":
			exp, ok := timeFromClaim(v)
			if !ok {
				return "", fmt.Errorf("invalid exp claim: %T", v)
			}
			builder.Expiration(exp)
			hasExpiration = true
		case "jti":
			if s, ok := v.(string); ok {
				builder.JwtID(s)
			}
		default:
			builder.Claim(k, v)
		}
	}

	// Set configured issuer if not already set
	if s.config.Issuer != "" {
		if _, ok := claimMap["iss"]; !ok {
			builder.Issuer(s.config.Issuer)
		}
	}

	// Set configured audience if not already set
	if s.config.Audience != "" {
		if _, ok := claimMap["aud"]; !ok {
			builder.Audience([]string{s.config.Audience})
		}
	}

	// A positive TTL wins over an exp supplied in the claims.
	if ttl > 0 {
		builder.Expiration(time.Now().Add(ttl))
		hasExpiration = true
	}
	if !hasExpiration {
		return "", errMissingExpiration
	}

	// Set issued at if not already set
	if _, ok := claimMap["iat"]; !ok {
		builder.IssuedAt(time.Now())
	}

	// Add token type for refresh tokens
	if tokenType == jwtauth.RefreshToken {
		builder.Claim("type", jwtauth.TokenTypeRefresh)
	}

	// Build the token
	token, err := builder.Build()
	if err != nil {
		return "", fmt.Errorf("failed to build token: %w", err)
	}

	// Get the signing key. There is no token yet, so kid is empty.
	jwkKey, err := s.config.KeySelector(s.config.KeySet, "")
	if err != nil {
		return "", err
	}

	// Sign the token
	signed, err := jwt.Sign(token, jwt.WithKey(s.config.Algorithm, jwkKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return string(signed), nil
}

// Revoke invalidates a refresh token by storing its revocation in the configured storage.
//
// This method implements the config.TokenStore interface for zerohttp.
// It revokes:
//   - The specific token (by sub:jti, sub:sid, or sub:exp)
//   - The entire session (by sid claim, if present)
//
// The claims parameter should be the normalized claims map (map[string]any).
// The storage TTL is the remaining time until the token expires. Claims without
// exp are revoked for Config.RevocationTTL, and already-expired tokens are not
// stored so a marker can never live forever.
func (s *TokenStore) Revoke(ctx context.Context, claims map[string]any) error {
	ttl, ok := s.revocationTTL(claims)
	if !ok {
		// The token is already expired; there is nothing to revoke.
		return nil
	}

	// Revoke by token key
	key := s.config.TokenKeyFunc(claims)
	if key != "" {
		if err := s.adapter.RevokeToken(ctx, key, ttl); err != nil {
			return fmt.Errorf("failed to revoke token: %w", err)
		}
	}

	// Revoke entire session if sid claim exists
	if sid, ok := claims["sid"].(string); ok && sid != "" {
		if err := s.adapter.RevokeSession(ctx, sid, ttl); err != nil {
			return fmt.Errorf("failed to revoke session: %w", err)
		}
	}

	return nil
}

// IsRevoked checks if a refresh token has been revoked.
//
// This method implements the config.TokenStore interface for zerohttp.
// It checks:
//   - If the specific token is revoked (by sub:jti, sub:sid, or sub:exp)
//   - If the entire session is revoked (by sid claim)
//
// Returns true if either the token or its session has been revoked.
func (s *TokenStore) IsRevoked(ctx context.Context, claims map[string]any) (bool, error) {
	// Check if session is revoked
	if sid, ok := claims["sid"].(string); ok && sid != "" {
		revoked, err := s.adapter.IsSessionRevoked(ctx, sid)
		if err != nil {
			return false, fmt.Errorf("failed to check session revocation: %w", err)
		}
		if revoked {
			return true, nil
		}
	}

	// Check if specific token is revoked
	key := s.config.TokenKeyFunc(claims)
	if key != "" {
		revoked, err := s.adapter.IsTokenRevoked(ctx, key)
		if err != nil {
			return false, fmt.Errorf("failed to check token revocation: %w", err)
		}
		if revoked {
			return true, nil
		}
	}

	return false, nil
}

// Close closes the token store and releases resources.
// This method implements the jwtauth.Store interface for zerohttp.
// It closes the underlying storage.
func (s *TokenStore) Close() error {
	return s.adapter.Close()
}

// keyIDFromToken returns the "kid" from the first signature of a JWS, or an
// empty string when the token has no kid.
func keyIDFromToken(tokenString string) (string, error) {
	msg, err := jws.Parse([]byte(tokenString))
	if err != nil {
		return "", err
	}

	sigs := msg.Signatures()
	if len(sigs) == 0 {
		return "", errNoSignature
	}

	kid, _ := sigs[0].ProtectedHeaders().KeyID()
	return kid, nil
}

// validateTimes applies the expiration and not-before checks that are enabled
// in the config. Each check is applied independently.
func (s *TokenStore) validateTimes(token jwt.Token) error {
	now := time.Now()

	if s.config.ValidateExpiration {
		exp, ok := token.Expiration()
		if !ok {
			return errMissingExpiration
		}
		if now.After(exp) {
			return errTokenExpired
		}
	}

	if s.config.ValidateNotBefore {
		if nbf, ok := token.NotBefore(); ok && now.Before(nbf) {
			return errTokenNotYetValid
		}
	}

	return nil
}

// timeFromClaim converts a claim value to a time.Time.
func timeFromClaim(value any) (time.Time, bool) {
	switch v := value.(type) {
	case time.Time:
		return v, true
	case int64:
		return time.Unix(v, 0), true
	case int:
		return time.Unix(int64(v), 0), true
	case float64:
		return time.Unix(int64(v), 0), true
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return time.Unix(i, 0), true
		}
		if f, err := v.Float64(); err == nil {
			return time.Unix(int64(f), 0), true
		}
	}
	return time.Time{}, false
}

// claimExpiration reads the exp claim as a time.Time.
func claimExpiration(claims map[string]any) (time.Time, bool) {
	return timeFromClaim(claims["exp"])
}

// revocationTTL returns the remaining lifetime for a revocation marker.
// Claims without exp use Config.RevocationTTL. The second result is false for
// already-expired tokens, which do not need a marker.
func (s *TokenStore) revocationTTL(claims map[string]any) (time.Duration, bool) {
	if exp, ok := claimExpiration(claims); ok {
		ttl := time.Until(exp)
		if ttl <= 0 {
			return 0, false
		}
		return ttl, true
	}

	ttl := s.config.RevocationTTL
	if ttl <= 0 {
		ttl = DefaultConfig().RevocationTTL
	}
	return ttl, ttl > 0
}

// calculateTTL returns the remaining time until token expiration, or the
// configured revocation fallback when exp is missing.
func (s *TokenStore) calculateTTL(claims map[string]any) time.Duration {
	ttl, ok := s.revocationTTL(claims)
	if !ok {
		return 0
	}
	return ttl
}

// tokenToMap converts a jwt.Token to map[string]any.
func tokenToMap(token jwt.Token) map[string]any {
	m := make(map[string]any)

	// Standard claims
	if sub, ok := token.Subject(); ok {
		m["sub"] = sub
	}
	if iss, ok := token.Issuer(); ok {
		m["iss"] = iss
	}
	if aud, ok := token.Audience(); ok {
		m["aud"] = aud
	}
	if exp, ok := token.Expiration(); ok {
		m["exp"] = exp.Unix()
	}
	if iat, ok := token.IssuedAt(); ok {
		m["iat"] = iat.Unix()
	}
	if nbf, ok := token.NotBefore(); ok {
		m["nbf"] = nbf.Unix()
	}
	if jti, ok := token.JwtID(); ok {
		m["jti"] = jti
	}

	// Extract all private claims using Keys() and Get()
	for _, key := range token.Keys() {
		if isStandardClaim(key) {
			continue
		}
		var v any
		if err := token.Get(key, &v); err == nil {
			m[key] = v
		}
	}

	return m
}

// isStandardClaim returns true if the claim key is a standard JWT claim
// that was already extracted above.
func isStandardClaim(key string) bool {
	switch key {
	case "sub", "iss", "aud", "exp", "iat", "nbf", "jti":
		return true
	}
	return false
}

// normalizeClaims converts various claim types to a copy of map[string]any.
// It accepts map[string]any, jwtauth.HS256Claims, and any other string-keyed
// map type, matching the core store contract.
func normalizeClaims(claims jwtauth.JWTClaims) (map[string]any, error) {
	if claims == nil {
		return make(map[string]any), nil
	}

	switch c := claims.(type) {
	case map[string]any:
		if c == nil {
			return make(map[string]any), nil
		}
		return copyClaims(c), nil
	case jwtauth.HS256Claims:
		if c == nil {
			return make(map[string]any), nil
		}
		return copyClaims(map[string]any(c)), nil
	default:
		v := reflect.ValueOf(claims)
		if !v.IsValid() || v.Kind() != reflect.Map || v.IsNil() || v.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("unsupported claims type: %T", claims)
		}
		out := make(map[string]any, v.Len())
		for _, key := range v.MapKeys() {
			out[key.String()] = v.MapIndex(key).Interface()
		}
		return out, nil
	}
}

// copyClaims returns a shallow copy so a generated token never retains a
// caller's map.
func copyClaims(claims map[string]any) map[string]any {
	out := make(map[string]any, len(claims))
	for key, value := range claims {
		out[key] = value
	}
	return out
}
