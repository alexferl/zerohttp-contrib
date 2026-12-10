---
title: Storage
weight: 5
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
- `storage.Locker`: `Lock`, `Unlock`, using a token so an expired lock held by
  another process is not released by mistake.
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

## Legacy module

The older `storage` module keeps its `NewRedisStorage` API for compatibility.
New code should use `storage/redis`.

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/storage/redis)
- [zerohttp storage interface](https://alexferl.github.io/zerohttp/docs/packages/storage/)
- [JWT auth module]({{< ref "/docs/middleware/jwtauth" >}})
