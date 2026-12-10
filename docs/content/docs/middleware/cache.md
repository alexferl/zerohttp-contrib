---
title: Cache
weight: 1
---

The Redis module under `middleware/cache/redis` provides an implementation of
the zerohttp cache middleware's `Store`. Cached responses are shared across
server instances.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/cache/redis
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `cache`, so alias the import to distinguish it from the
core middleware package.

```go
import (
    rediscache "github.com/alexferl/zerohttp-contrib/middleware/cache/redis"
    zcache "github.com/alexferl/zerohttp/middleware/cache"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := rediscache.New(client, rediscache.Config{
    KeyPrefix: "zerohttp:cache",
})

app.Use(zcache.New(zcache.Config{
    DefaultTTL: time.Minute,
    Store:      store,
}))
```

`redis.Config` has one field:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | empty | Prefix for Redis keys. The final key is `<prefix>:<cache key>`. |

The client may be `*redis.Client`, `*redis.ClusterClient`,
`redis.UniversalClient`, or any type implementing the module's `Client`
interface. Middleware behavior, invalidation, and `cache.Record` are documented
in the core cache page.

## Legacy module

The older `middleware/cache` module keeps its `NewRedisStore` API for
compatibility. New code should use `middleware/cache/redis`. The older module
continues to implement the same core `cache.Store` interface, so switching is a
matter of changing the import path and type names.

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/cache/redis)
- [zerohttp cache middleware](https://alexferl.github.io/zerohttp/docs/middleware/cache/)
