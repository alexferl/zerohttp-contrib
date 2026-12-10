---
title: Cache
weight: 1
---

The cache module provides a Redis implementation of the zerohttp cache
middleware's `Store`. Cached responses are shared across server instances.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/cache
go get github.com/redis/go-redis/v9
```

## Usage

```go
import (
    "github.com/alexferl/zerohttp-contrib/middleware/cache"
    zcache "github.com/alexferl/zerohttp/middleware/cache"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := cache.NewRedisStore(client, cache.RedisStoreConfig{
    KeyPrefix: "zerohttp:cache",
})

app.Use(zcache.New(zcache.Config{
    DefaultTTL: time.Minute,
    Store:      store,
}))
```

`RedisStoreConfig` has one field:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | empty | Prefix for Redis keys. The final key is `<prefix>:<cache key>`. |

The client may be `*redis.Client`, `*redis.ClusterClient`,
`redis.UniversalClient`, or any type implementing the module's `RedisClient`
interface. Middleware behavior, invalidation, and `cache.Record` are documented
in the core cache page.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/cache)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/cache)
- [zerohttp cache middleware](https://alexferl.github.io/zerohttp/docs/middleware/cache/)
