// Package jwtauth provides a lestrrat-go/jwx implementation of the zerohttp
// JWT middleware's Store, including validation, signing, and revocation.
// Import it as jwxjwtauth to distinguish it from the core jwtauth package.
//
// Configuration and token store behavior are the same as the previous
// middleware/jwtauth module; the storage backend is any storage.Storage
// implementation. Use storage/redis for production revocation and locking.
//
// Validation requires an exp claim and enforces Config.RequiredClaims.
// Generated tokens also require exp, either from the ttl or from the claims.
// Revocation markers are bounded by the token's remaining lifetime, with
// Config.RevocationTTL used when claims have no exp.
package jwtauth
