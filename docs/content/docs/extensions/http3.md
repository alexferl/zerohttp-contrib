---
title: HTTP/3
weight: 2
---

The HTTP/3 extension wraps `quic-go/http3` and implements zerohttp's HTTP/3
server interfaces. zerohttp starts it next to the HTTPS listener and applies
the shared TLS settings.

```shell
go get github.com/alexferl/zerohttp-contrib/extensions/http3
go get github.com/quic-go/quic-go
```

## Usage

```go
import (
    zh "github.com/alexferl/zerohttp"
    "github.com/alexferl/zerohttp-contrib/extensions/http3"
)

certFile, keyFile := "cert.pem", "key.pem"

app := zh.New(zh.Config{
    TLS: zh.TLSConfig{
        Addr:     ":8443",
        CertFile: certFile,
        KeyFile:  keyFile,
    },
})

h3Server := http3.New(":8443", app)
app.SetHTTP3Server(h3Server)

log.Fatal(app.StartTLS(certFile, keyFile))
```

HTTP/3 starts automatically alongside HTTPS, and zerohttp shuts both down
together. Setting `Extensions.HTTP3Server` at construction is equivalent to
`SetHTTP3Server`.

For automatic certificates, build the server with the same manager used by the
rest of the application:

```go
h3Server := http3.NewWithAutocert(":443", app, mgr)
app.SetHTTP3Server(h3Server)
```

`NewWithAutocert` configures `GetCertificate` and the `h3` ALPN protocol.
Without it, pass a server whose `TLSConfig` already has a certificate source.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/http3)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/extensions/http3)
- [zerohttp HTTP/3 interface](https://alexferl.github.io/zerohttp/docs/packages/extensions/http3/)
