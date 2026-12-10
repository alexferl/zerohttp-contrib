---
title: Compression
weight: 2
---

The compression backends live under `middleware/compress/<codec>` and add
Brotli and Zstd codecs to the zerohttp compression middleware. Gzip and Deflate
remain in the core. Each backend is a separate module, so an application only
pulls the codec dependency it uses.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/compress/brotli
go get github.com/alexferl/zerohttp-contrib/middleware/compress/zstd
```

## Usage

Both packages are named `compress`, so alias the imports to distinguish them
from the core middleware package.

```go
import (
    brotlicompress "github.com/alexferl/zerohttp-contrib/middleware/compress/brotli"
    zstdcompress "github.com/alexferl/zerohttp-contrib/middleware/compress/zstd"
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
        brotlicompress.Provider{},
        zstdcompress.Provider{},
    },
}))
```

Providers:

| Provider | Encoding | Level |
|---|---|---|
| `brotlicompress.Provider` | `br` | `Level` 1 to 11; zero uses 4 |
| `zstdcompress.Provider` | `zstd` | `Level` from `zstd.SpeedFastest` to `zstd.SpeedBestCompression`; zero uses `zstd.SpeedDefault` |

Algorithms are tried in order based on the client's `Accept-Encoding` header,
so list the preferred encoding first. The core compression page covers MIME
types, path filters, and the rest of the middleware config.

## Legacy module

The older `middleware/compress` module provides both providers from a single
module and keeps its `BrotliProvider` and `ZstdProvider` API for compatibility.
New code should use the per-codec modules.

## Reference

- [API reference (Brotli)](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/compress/brotli)
- [API reference (Zstd)](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/compress/zstd)
- [zerohttp compression middleware](https://alexferl.github.io/zerohttp/docs/middleware/compress/)
