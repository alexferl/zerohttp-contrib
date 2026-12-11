---
title: JWX
weight: 1
---

The jwx module under `middleware/jwtauth/jwx` implements the zerohttp JWT
middleware's `Store` with
[lestrrat-go/jwx](https://github.com/lestrrat-go/jwx), including validation,
signing, and revocation. Use it with a `storage.Storage` backend for
revocation; the Redis storage module implements the required locking.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/jwtauth/jwx
go get github.com/alexferl/zerohttp-contrib/storage/redis
go get github.com/lestrrat-go/jwx/v3
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `jwtauth`, so alias the import to distinguish it from the
core middleware package.

```go
import (
    jwxjwtauth "github.com/alexferl/zerohttp-contrib/middleware/jwtauth/jwx"
    redisstorage "github.com/alexferl/zerohttp-contrib/storage/redis"
    zjwtauth "github.com/alexferl/zerohttp/middleware/jwtauth"
    "github.com/lestrrat-go/jwx/v3/jwa"
    "github.com/lestrrat-go/jwx/v3/jwk"
    "github.com/redis/go-redis/v9"
)

key, _ := jwk.Import([]byte("your-secret-key-at-least-32-bytes-long!"))
keySet := jwk.NewSet()
keySet.AddKey(key)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
storage := redisstorage.New(client, redisstorage.Config{
    KeyPrefix: "myapp:",
})

tokenStore := jwxjwtauth.NewAtomicTokenStore(jwxjwtauth.Config{
    KeySet:    keySet,
    Algorithm: jwa.HS256(),
    Storage:   storage,
})

app.Use(zjwtauth.New(zjwtauth.Config{
    Store:          tokenStore,
    RequiredClaims: []string{"sub"},
}))
```

`jwxjwtauth.Config` fields:

| Field | Description |
|---|---|
| `KeySet` | JWK set used for validation and signing. Required. |
| `Storage` | Revocation backend. Required. |
| `Algorithm` | Signing algorithm. Defaults to `jwa.HS256()`. |
| `Issuer`, `Audience` | Expected claims, enforced when the matching `Validate` field is true. |
| `RequiredClaims` | Claims that must be present. Validation fails when any are missing. |
| `RevocationTTL` | Fallback lifetime for a revocation marker when claims have no `exp`. Defaults to 7 days. |
| `TokenKeyFunc` | Builds the revocation key from claims. Defaults to `sub:jti`, then `sub:sid`, then `sub:exp`. |
| `KeySelector` | Chooses the signing or validation key. Defaults to matching `kid`, then the first key. |

Validation requires an `exp` claim by default and rejects tokens without one.
Set `DisableExpirationValidation` only when integrating with a provider whose
tokens use a different expiry scheme. Generation also refuses to sign claims
that would produce a token without `exp`: it uses the ttl when positive, then
preserves an `exp` already present in the claims. Claims may be a
`map[string]any`, the core `jwtauth.HS256Claims` type, or any other custom
string-keyed map.

Use `NewAtomicTokenStore` when the storage implements `storage.Locker`, as the
Redis storage does. It makes refresh-token rotation single-use with an atomic
consume operation. Use `NewTokenStore` for backends without locking; refresh
rotation then falls back to non-atomic revocation checks.

Revocation markers use the token's remaining lifetime. Claims without `exp` use
`RevocationTTL`, and already-expired tokens are not stored, so a marker never
lives forever.

Token extraction, cookies, handlers, and path filters are configured on the
core middleware's `Config`, not on this store. See the zerohttp JWT page for
those options.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/jwtauth)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/jwtauth/jwx)
- [zerohttp JWT middleware](https://alexferl.github.io/zerohttp/docs/middleware/jwtauth/)
- [Redis storage adapter](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/storage/redis)
