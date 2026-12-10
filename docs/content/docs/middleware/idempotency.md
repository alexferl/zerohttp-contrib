---
title: Idempotency
weight: 3
---

The idempotency module provides a Redis implementation of the zerohttp
idempotency middleware's store and distributed locker.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/idempotency
go get github.com/redis/go-redis/v9
```

## Usage

```go
import (
    "github.com/alexferl/zerohttp-contrib/middleware/idempotency"
    zidempotency "github.com/alexferl/zerohttp/middleware/idempotency"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := idempotency.NewRedisStore(client, idempotency.RedisStoreConfig{
    KeyPrefix: "idempotency",
    LockTTL:   30 * time.Second,
})

app.Use(zidempotency.New(zidempotency.Config{
    Store: store,
}))
```

`RedisStoreConfig` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | empty | Prefix for records and locks. |
| `LockTTL` | `30s` | TTL for in-flight request locks. |

The store implements both `idempotency.Store` and `zerohttp/storage.Locker`, so
concurrent requests with the same idempotency key wait for the in-flight
request instead of processing twice. See the core idempotency page for key
requirements, TTLs, and response handling.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/idempotency)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/idempotency)
- [zerohttp idempotency middleware](https://alexferl.github.io/zerohttp/docs/middleware/idempotency/)
