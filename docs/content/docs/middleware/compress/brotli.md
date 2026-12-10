---
title: Brotli
weight: 1
---

The Brotli module under `middleware/compress/brotli` provides a provider for
the zerohttp compression middleware. Brotli typically provides 20-26% better
compression than gzip.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/compress/brotli
```

## Usage

The package is named `compress`, so alias the import to distinguish it from
the core middleware package.

```go
import (
    brotlicompress "github.com/alexferl/zerohttp-contrib/middleware/compress/brotli"
    zcompress "github.com/alexferl/zerohttp/middleware/compress"
)

app.Use(zcompress.New(zcompress.Config{
    Level: 6,
    Algorithms: []zcompress.Algorithm{
        "br",
        zcompress.Gzip,
    },
    Providers: []zcompress.Provider{
        brotlicompress.Provider{},
    },
}))
```

`Provider` has one field:

| Field | Default | Description |
|---|---|---|
| `Level` | `4` | Brotli compression level from 1 (fastest) to 11 (best). `brotli.BestSpeed` (0) cannot be selected because zero means the default. |

Algorithms are tried in order based on the client's `Accept-Encoding` header,
so list the preferred encoding first. The core compression page covers MIME
types, path filters, and the rest of the middleware config.

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/compress/brotli)
- [zerohttp compression middleware](https://alexferl.github.io/zerohttp/docs/middleware/compress/)
