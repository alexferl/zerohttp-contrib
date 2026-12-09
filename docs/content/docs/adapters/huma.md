---
title: Huma
weight: 1
---

The Huma adapter lets you use [Huma](https://github.com/danielgtaylor/huma)
routing and OpenAPI 3.1 generation on top of a zerohttp server.

```shell
go get github.com/alexferl/zerohttp-contrib/adapters/huma
```

## Usage

```go
import (
    "context"
    "net/http"

    zh "github.com/alexferl/zerohttp"
    zchuma "github.com/alexferl/zerohttp-contrib/adapters/huma"
    "github.com/danielgtaylor/huma/v2"
)

app := zh.New()

config := huma.DefaultConfig("My API", "1.0.0")
api := zchuma.New(app, config)

huma.Register(api, huma.Operation{
    OperationID: "greeting",
    Method:      http.MethodGet,
    Path:        "/greeting/{name}",
    Summary:     "Get a greeting",
}, func(ctx context.Context, input *GreetingInput) (*GreetingOutput, error) {
    resp := &GreetingOutput{}
    resp.Body.Message = "Hello, " + input.Name + "!"
    return resp, nil
})

log.Fatal(app.Start())
```

The adapter exposes:

- `New(server, config) huma.API`: register a Huma API on a zerohttp server.
- `NewAdapter(server) huma.Adapter`: use the adapter directly.
- `NewContext(op, r, w) huma.Context`: bridge a request in custom handlers.
- `Unwrap(huma.Context) (*http.Request, http.ResponseWriter)`: reach the
  underlying request and response writer.

Once running, the OpenAPI document is served at `/openapi.json` and the
documentation UI at `/docs`, using the paths from your Huma config.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/adapters/huma)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/adapters/huma)
- [Huma documentation](https://huma.rocks/)
