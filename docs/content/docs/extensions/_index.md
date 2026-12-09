---
title: Extensions
weight: 3
---

Extensions implement the optional protocol interfaces defined by zerohttp. Each
module wraps one third-party library, so only applications that use the feature
pay for the dependency.

| Extension | Implements | Core interface |
|---|---|---|
| [`autocert`](autocert) | Automatic TLS certificates with `golang.org/x/crypto/acme/autocert` | [Autocert](https://alexferl.github.io/zerohttp/docs/packages/extensions/autocert/) |
| [`http3`](http3) | HTTP/3 with `quic-go` | [HTTP/3](https://alexferl.github.io/zerohttp/docs/packages/extensions/http3/) |
| [`websocket`](websocket) | WebSocket with `gorilla/websocket` | [WebSocket](https://alexferl.github.io/zerohttp/docs/packages/extensions/websocket/) |
| [`webtransport`](webtransport) | WebTransport with `quic-go/webtransport-go` | [WebTransport](https://alexferl.github.io/zerohttp/docs/packages/extensions/webtransport/) |

Register extensions through `zh.Config.Extensions` or the matching `Set`
method on the server.
