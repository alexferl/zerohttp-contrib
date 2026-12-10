---
title: Redis
weight: 1
---

The Redis module under `storage/redis` provides an implementation of zerohttp's
`storage.Storage` interface, plus the optional `Locker` and `Inspector`
interfaces that middleware use for distributed coordination.

```shell
go get github.com/alexferl/zerohttp-contrib/storage/redis
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `storage`, so alias the import to distinguish it from the
zerohttp storage package.

```go
import (
    redisstorage "github.com/alexferl/zerohttp-contrib/storage/redis"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

storage := redisstorage.New(client, redisstorage.Config{
    KeyPrefix: "myapp:",
    LockTTL:   30 * time.Second,
})
```

`redisstorage.Config` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | empty | Prefix prepended to every key. |
| `LockTTL` | `30s` | Default TTL for distributed locks. |

`redisstorage.Storage` implements:

- `storage.Storage`: `Get`, `Set`, `Delete`, `Close`.
- `storage.Locker`: `Lock`, `Unlock`. `Lock` stores a random token with the
  lock and returns it. `Unlock` releases the lock only when the caller presents
  that token, using a Lua compare-and-delete. A stale token, for example after
  the TTL expired and another process acquired the lock, leaves the new lock in
  place and returns `storage.ErrLockNotHeld`.
- `storage.Inspector`: `TTL`.

## When to use it

Use `storage/redis` directly when building a custom middleware backend or when
wrapping it for JWT revocation. The cache, idempotency, and rate-limit modules
ship their own Redis stores because they serialize middleware-specific records
and use Lua scripts for atomic operations.

For JWT authentication, the Redis storage provides the revocation backend and
the locking needed for atomic refresh-token rotation:

```go
tokenStore := jwtauth.NewAtomicTokenStore(jwtauth.Config{
    KeySet:  keySet,
    Storage: storage,
})
```

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/storage/redis)
- [zerohttp storage interface](https://alexferl.github.io/zerohttp/docs/packages/storage/)
- [JWT auth module]({{< ref "/docs/middleware/jwtauth/jwx" >}})
