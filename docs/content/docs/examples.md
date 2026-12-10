---
title: Examples
weight: 7
---

Every module has a runnable example under
[`examples/`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples).
Each example is its own module, so run it from its directory:

```shell
cd examples/middleware/cache
go run .
```

## Configuration

| Example | Description |
|---|---|
| [`config`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/config) | TOML, environment, and flag loading with explicit registrations |

## Adapters

| Example | Description |
|---|---|
| [`adapters/huma`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/adapters/huma) | OpenAPI 3.1 API with a Huma operation |
| [`adapters/zerolog`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/adapters/zerolog) | Structured logging with console output |

## Extensions

| Example | Description |
|---|---|
| [`extensions/autocert`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/autocert) | Let's Encrypt certificates with automatic renewal |
| [`extensions/http3`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/http3) | HTTP/3 over QUIC with TLS |
| [`extensions/http3_autocert`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/http3_autocert) | HTTP/3 with automatic certificates |
| [`extensions/websocket`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/websocket) | WebSocket echo server with a browser UI |
| [`extensions/webtransport`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/webtransport) | WebTransport streams and datagrams |
| [`extensions/webtransport_autocert`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/extensions/webtransport_autocert) | WebTransport with automatic certificates |

## Middleware backends

| Example | Description |
|---|---|
| [`middleware/cache`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/cache) | Redis response cache with ETags and `Vary` |
| [`middleware/compress`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/compress) | Brotli, Zstd, Gzip, and Deflate compression |
| [`middleware/idempotency`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/idempotency) | Redis-backed idempotent payments |
| [`middleware/jwtauth`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/jwtauth) | JWX tokens, refresh rotation, and Redis revocation |
| [`middleware/ratelimit`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/ratelimit) | Distributed sliding-window rate limits |
| [`middleware/tracer`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/tracer) | OpenTelemetry traces exported to Jaeger |

## SSE backends

| Example | Description |
|---|---|
| [`sse/redis`](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/sse/redis) | Cross-instance SSE broadcast over Redis Pub/Sub |

Complete applications built on zerohttp and this repository are listed in the
[zerohttp examples page](https://alexferl.github.io/zerohttp/docs/examples/).
