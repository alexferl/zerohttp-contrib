---
title: Middleware backends
weight: 4
---

These modules provide the distributed stores used by zerohttp middleware.
Install the core middleware for the behavior and one of these modules for the
Redis-backed state.

| Module | Core middleware | Purpose |
|---|---|---|
| [`cache`](cache) | [Cache](https://alexferl.github.io/zerohttp/docs/middleware/cache/) | Shared response cache |
| [`compress`](compress) | [Compression](https://alexferl.github.io/zerohttp/docs/middleware/compress/) | Brotli and Zstd codecs |
| [`idempotency`](idempotency) | [Idempotency](https://alexferl.github.io/zerohttp/docs/middleware/idempotency/) | Distributed idempotency records and locks |
| [`jwtauth`](jwtauth) | [JWT Auth](https://alexferl.github.io/zerohttp/docs/middleware/jwtauth/) | JWT validation, signing, and revocation |
| [`ratelimit`](ratelimit) | [Rate limiting](https://alexferl.github.io/zerohttp/docs/middleware/ratelimit/) | Shared rate-limit counters |
| [`tracer`](tracer) | [Tracer](https://alexferl.github.io/zerohttp/docs/middleware/tracer/) | OpenTelemetry tracer implementation |

Each store implements the interface from the corresponding zerohttp middleware,
so configuration stays in the core middleware's `Config`.
