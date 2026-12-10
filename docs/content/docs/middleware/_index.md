---
title: Middleware backends
weight: 4
---

These modules provide the distributed stores used by zerohttp middleware.
Install the core middleware for the behavior and one of these modules for the
Redis-backed state. Backend modules live under the interface they implement, so
additional backends can share the same parent path.

| Module | Core middleware | Purpose |
|---|---|---|
| [`cache/redis`](cache/redis) | [Cache](https://alexferl.github.io/zerohttp/docs/middleware/cache/) | Shared response cache |
| [`compress/brotli`](compress/brotli) | [Compression](https://alexferl.github.io/zerohttp/docs/middleware/compress/) | Brotli codec |
| [`compress/zstd`](compress/zstd) | [Compression](https://alexferl.github.io/zerohttp/docs/middleware/compress/) | Zstd codec |
| [`idempotency/redis`](idempotency/redis) | [Idempotency](https://alexferl.github.io/zerohttp/docs/middleware/idempotency/) | Distributed idempotency records and locks |
| [`jwtauth/jwx`](jwtauth/jwx) | [JWT Auth](https://alexferl.github.io/zerohttp/docs/middleware/jwtauth/) | JWT validation, signing, and revocation |
| [`ratelimit/redis`](ratelimit/redis) | [Rate limiting](https://alexferl.github.io/zerohttp/docs/middleware/ratelimit/) | Shared rate-limit counters |
| [`tracer/otel`](tracer/otel) | [Tracer](https://alexferl.github.io/zerohttp/docs/middleware/tracer/) | OpenTelemetry tracer implementation |

Each store implements the interface from the corresponding zerohttp middleware,
so configuration stays in the core middleware's `Config`. The older
`middleware/cache`, `middleware/compress`, `middleware/idempotency`,
`middleware/jwtauth`, `middleware/ratelimit`, and `middleware/tracer` modules
remain available for compatibility.
