---
title: Idempotency
weight: 3
---

The Redis module under `middleware/idempotency/redis` provides an
implementation of the zerohttp idempotency middleware's store and distributed
locker.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `idempotency`, so alias the import to distinguish it from
the core middleware package.

```go
import (
    redisidempotency "github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis"
    zidempotency "github.com/alexferl/zerohttp/middleware/idempotency"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := redisidempotency.New(client, redisidempotency.Config{
    KeyPrefix: "idempotency",
    LockTTL:   30 * time.Second,
})

app.Use(zidempotency.New(zidempotency.Config{
    Store: store,
}))
```

`redis.Config` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | empty | Prefix for records and locks. |
| `LockTTL` | `30s` | TTL for in-flight request locks. |

The store implements both `idempotency.Store` and `zerohttp/storage.Locker`, so
concurrent requests with the same idempotency key wait for the in-flight
request instead of processing twice. See the core idempotency page for key
requirements, TTLs, and response handling.

## Legacy module

The older `middleware/idempotency` module keeps its `NewRedisStore` API for
compatibility. New code should use `middleware/idempotency/redis`.

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/idempotency/redis)
- [zerohttp idempotency middleware](https://alexferl.github.io/zerohttp/docs/middleware/idempotency/)
