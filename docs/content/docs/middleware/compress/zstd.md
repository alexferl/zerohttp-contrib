---
title: Zstd
weight: 2
---

The Zstd module under `middleware/compress/zstd` provides a provider for the
zerohttp compression middleware. Zstd provides excellent compression ratios
with very fast decompression.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/compress/zstd
```

## Usage

The package is named `compress`, so alias the import to distinguish it from
the core middleware package.

```go
import (
    zstdcompress "github.com/alexferl/zerohttp-contrib/middleware/compress/zstd"
    zcompress "github.com/alexferl/zerohttp/middleware/compress"
)

app.Use(zcompress.New(zcompress.Config{
    Level: 6,
    Algorithms: []zcompress.Algorithm{
        "zstd",
        zcompress.Gzip,
    },
    Providers: []zcompress.Provider{
        zstdcompress.Provider{},
    },
}))
```

`Provider` has one field:

| Field | Default | Description |
|---|---|---|
| `Level` | `zstd.SpeedDefault` | One of `zstd.SpeedFastest`, `zstd.SpeedDefault`, `zstd.SpeedBetterCompression`, or `zstd.SpeedBestCompression`. Other levels are rejected by the encoder. |

Algorithms are tried in order based on the client's `Accept-Encoding` header,
so list the preferred encoding first. The core compression page covers MIME
types, path filters, and the rest of the middleware config.

## Reference

- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/compress/zstd)
- [zerohttp compression middleware](https://alexferl.github.io/zerohttp/docs/middleware/compress/)
