---
title: Autocert
weight: 1
---

The autocert extension wraps `golang.org/x/crypto/acme/autocert` to provide
Let's Encrypt certificates for zerohttp. The wrapper adds the hostname list
that zerohttp needs when it starts HTTP/3 and WebTransport alongside HTTPS.

```shell
go get github.com/alexferl/zerohttp-contrib/extensions/autocert
go get golang.org/x/crypto/acme/autocert
```

## Usage

```go
import (
    zh "github.com/alexferl/zerohttp"
    zcautocert "github.com/alexferl/zerohttp-contrib/extensions/autocert"
    "golang.org/x/crypto/acme/autocert"
)

hosts := []string{"example.com", "www.example.com"}
mgr := zcautocert.New(
    autocert.DirCache("/var/cache/certs"),
    hosts,
)

app := zh.New(zh.Config{
    Addr: ":80",
    TLS:  zh.TLSConfig{Addr: ":443"},
    Extensions: zh.ExtensionsConfig{
        AutocertManager: mgr,
    },
})

log.Fatal(app.StartAutoTLS())
```

`StartAutoTLS` serves ACME HTTP-01 challenges on the plain HTTP address,
redirects other traffic to HTTPS, and provisions certificates on demand.

`New` accepts any `autocert.Cache`, so use `autocert.DirCache` with a
persistent, restricted directory in production. The wrapper exposes the
embedded manager, `GetCertificate`, `HTTPHandler`, and `Hostnames`.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/autocert)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/extensions/autocert)
- [zerohttp autocert interface](https://alexferl.github.io/zerohttp/docs/packages/extensions/autocert/)
