---
title: Tracer
weight: 6
---

The tracer module implements zerohttp's tracer interface with OpenTelemetry.
It provides helpers for OTLP over HTTP or gRPC and a wrapper for an existing
OpenTelemetry tracer.

```shell
go get github.com/alexferl/zerohttp-contrib/middleware/tracer
```

## Usage

```go
import (
    "context"

    zh "github.com/alexferl/zerohttp"
    "github.com/alexferl/zerohttp-contrib/middleware/tracer"
    ztracer "github.com/alexferl/zerohttp/middleware/tracer"
)

tracerImpl, shutdown, err := tracer.NewHTTPDefault(
    context.Background(),
    "my-service",
    "localhost:4318",
    true,
)
if err != nil {
    log.Fatal(err)
}
defer shutdown()

app := zh.New(zh.Config{
    Tracer: ztracer.Config{TracerField: tracerImpl},
})
```

Constructors:

| Function | Description |
|---|---|
| `NewHTTPDefault(ctx, service, endpoint, insecure)` | OTLP/HTTP exporter with a batching provider. Returns the tracer, a shutdown function, and an error. |
| `NewGRPCDefault(ctx, service, endpoint, insecure)` | OTLP/gRPC exporter with the same return values. |
| `NewOTelTracer(otelTrace.Tracer)` | Wrap a tracer you configured yourself. |

Setting `TracerField` in `zh.Config.Tracer` makes `zh.New` install the tracing
middleware automatically. Do not also call `app.Use(ztracer.New(...))`, or each
request produces duplicate spans. Span naming and path filters are configured
on the core middleware's `Config`.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/middleware/tracer)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/middleware/tracer)
- [zerohttp tracer middleware](https://alexferl.github.io/zerohttp/docs/middleware/tracer/)
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/)
