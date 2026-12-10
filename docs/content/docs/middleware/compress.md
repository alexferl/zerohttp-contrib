---
title: Compression
weight: 2
---

The compression module adds Brotli and Zstd codecs to the zerohttp compression
middleware. Gzip and Deflate remain in the core.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/compress
```

## Usage

```go
import (
    "github.com/alexferl/zerohttp-contrib/middleware/compress"
    zcompress "github.com/alexferl/zerohttp/middleware/compress"
)

app.Use(zcompress.New(zcompress.Config{
    Level: 6,
    Algorithms: []zcompress.Algorithm{
        "br",
        "zstd",
        zcompress.Gzip,
        zcompress.Deflate,
    },
    Providers: []zcompress.Provider{
        compress.BrotliProvider{},
        compress.ZstdProvider{},
    },
}))
```

Providers:

| Provider | Encoding | Level |
|---|---|---|
| `BrotliProvider` | `br` | `Level` 1 to 11; zero uses 4 |
| `ZstdProvider` | `zstd` | `Level` from `zstd.SpeedFastest` to `zstd.SpeedBestCompression`; zero uses `zstd.SpeedDefault` |

Algorithms are tried in order based on the client's `Accept-Encoding` header,
so list the preferred encoding first. The core compression page covers MIME
types, path filters, and the rest of the middleware config.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/compress)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/compress)
- [zerohttp compression middleware](https://alexferl.github.io/zerohttp/docs/middleware/compress/)
