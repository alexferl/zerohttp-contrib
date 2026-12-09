---
title: Rate limiting
weight: 5
---

The ratelimit module provides a Redis implementation of the zerohttp rate-limit
middleware's `Store`. Limits are shared across server instances.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/ratelimit
go get github.com/redis/go-redis/v9
```

## Usage

```go
import (
    contribRatelimit "github.com/alexferl/zerohttp-contrib/middleware/ratelimit"
    zratelimit "github.com/alexferl/zerohttp/middleware/ratelimit"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := contribRatelimit.NewRedisStore(client, contribRatelimit.RedisStoreConfig{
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

`RedisStoreConfig` fields:

| Field | Default | Description |
|---|---|---|
| `Algorithm` | `TokenBucket` | `TokenBucket`, `SlidingWindow`, or `FixedWindow`. |
| `Window` | `1m` | Window duration. |
| `Rate` | `100` | Requests allowed per window. |
| `KeyPrefix` | `ratelimit:` | Prefix for Redis keys. |

Keep `Algorithm`, `Window`, and `Rate` consistent between the store and the
middleware config: the store uses them to evaluate the Lua scripts that update
each key.

The Redis store uses Lua scripts so check and record are atomic. Keys expire
automatically after their window elapses.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/ratelimit)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/ratelimit)
- [zerohttp rate limiting middleware](https://alexferl.github.io/zerohttp/docs/middleware/ratelimit/)
