---
title: Redis
weight: 1
---

The Redis module under `middleware/ratelimit/redis` provides an implementation
of the zerohttp rate-limit middleware's `Store`. Limits are shared across
server instances.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/ratelimit/redis
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `ratelimit`, so alias the import to distinguish it from
the core middleware package.

```go
import (
    redisratelimit "github.com/alexferl/zerohttp-contrib/middleware/ratelimit/redis"
    zratelimit "github.com/alexferl/zerohttp/middleware/ratelimit"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := redisratelimit.New(client, redisratelimit.Config{
    Algorithm: zratelimit.SlidingWindow,
    Window:    time.Minute,
    Rate:      100,
    KeyPrefix: "ratelimit:",
})

app.Use(zratelimit.New(zratelimit.Config{
    Algorithm: zratelimit.SlidingWindow,
    Window:    time.Minute,
    Rate:      100,
    Store:     store,
}))
```

`redis.Config` fields:

| Field | Default | Description |
|---|---|---|
| `Algorithm` | `TokenBucket` | `TokenBucket`, `SlidingWindow`, or `FixedWindow`. |
| `Window` | `1m` | Window duration. |
| `Rate` | `100` | Requests allowed per window. |
| `KeyPrefix` | `ratelimit:` | Prefix for Redis keys. |
| `FailOpen` | `false` | Allow requests when Redis or a Lua script fails. When false, a failed check denies the request. |

Keep `Algorithm`, `Window`, and `Rate` consistent between the store and the
middleware config: the store uses them to evaluate the Lua scripts that update
each key.

The Redis store uses Lua scripts so check and record are atomic. Keys expire
when their window or bucket is no longer needed, and the token bucket refresh
keeps the key alive until the bucket can refill fully.

Redis errors follow `FailOpen`: with the default `false` the check is denied,
keeping the limit enforced during a Redis outage. Set `FailOpen: true` to admit
requests instead. A failed check reports zero remaining requests and a reset
one window away because the stored state is unknown.

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/ratelimit/redis)
- [zerohttp rate limiting middleware](https://alexferl.github.io/zerohttp/docs/middleware/ratelimit/)
