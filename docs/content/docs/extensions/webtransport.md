---
title: WebTransport
weight: 4
---

The WebTransport extension wraps `quic-go/webtransport-go`. WebTransport runs
on HTTP/3 and provides multiplexed streams and datagrams over a single
connection.

```shell
go get github.com/alexferl/zerohttp-contrib/extensions/webtransport
go get github.com/quic-go/quic-go
go get github.com/quic-go/webtransport-go
```

## Usage

```go
import (
    zh "github.com/alexferl/zerohttp"
    zcwt "github.com/alexferl/zerohttp-contrib/extensions/webtransport"
    quichttp3 "github.com/quic-go/quic-go/http3"
    "github.com/quic-go/webtransport-go"
)

certFile, keyFile := "cert.pem", "key.pem"

app := zh.New(zh.Config{
    TLS: zh.TLSConfig{Addr: ":8443", CertFile: certFile, KeyFile: keyFile},
})

h3 := &quichttp3.Server{Addr: ":8443", Handler: app}
wtServer := zcwt.New(h3)
wtServer.CheckOrigin = func(r *http.Request) bool { return true }

webtransport.ConfigureHTTP3Server(h3)
app.SetWebTransportServer(wtServer)

app.CONNECT("/wt", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    sess, err := wtServer.Upgrade(w, r)
    if err != nil {
        return err
    }
    go handleSession(sess)
    return nil
}))

log.Fatal(app.ListenAndServeTLS(certFile, keyFile))
```

The same HTTP/3 server instance must be handed to `zcwt.New`, configured with
`webtransport.ConfigureHTTP3Server`, and used by zerohttp. webtransport-go keeps
the QUIC connection to session-manager mapping per server instance, so creating
a second server breaks upgrades.

WebTransport requires TLS. Serve it from the same QUIC listener as HTTP/3 when
clients need both protocols.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/webtransport)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/extensions/webtransport)
- [zerohttp WebTransport interface](https://alexferl.github.io/zerohttp/docs/packages/extensions/webtransport/)
