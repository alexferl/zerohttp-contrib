# zerohttp-contrib [![Go Reference](https://pkg.go.dev/badge/github.com/alexferl/zerohttp-contrib.svg)](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib) [![Coverage Status](https://coveralls.io/repos/github/alexferl/zerohttp-contrib/badge.svg?branch=master)](https://coveralls.io/github/alexferl/zerohttp-contrib?branch=master)

Optional adapters and extensions for [zerohttp](https://github.com/alexferl/zerohttp). Each module is standalone - import only what you need.

Full documentation: [alexferl.github.io/zerohttp-contrib](https://alexferl.github.io/zerohttp-contrib/)

## Installation

```bash
go get github.com/alexferl/zerohttp-contrib/<category>/<name>
```

Root modules use their directory name directly, for example
`github.com/alexferl/zerohttp-contrib/config`.

## Configuration

| Module   | Description                                                                                        | Example |
|----------|----------------------------------------------------------------------------------------------------|---------|
| `config` | TOML, environment, and flag loader built on [viper](https://github.com/spf13/viper) and [pflag](https://github.com/spf13/pflag) | [examples/config](examples/config) |

The `config` module packages the conventions used by the zerohttp starter and
examples: the application name drives the environment prefix and config file
search paths, and precedence is flags > environment > file > defaults. Flags
can be registered explicitly or derived from a config struct with `Register`,
and `Unmarshal` supports nested config structs with environment overrides for
scalars, slices, and string-keyed maps. Scalars, slices, and maps use the
generic `Value`, `Slice`, and `StringMap` registration methods and the
`GetValue`, `GetSlice`, and `GetStringMap` getters. The typed scalar methods
remain for compatibility but are deprecated in favor of the generic APIs.
`IsExplicit` reports whether a value came from a flag, environment variable, or
file, which supports computed defaults.

| Type | Flags | Environment | File | Defaults |
| --- | --- | --- | --- | --- |
| Scalars: string, bool, signed and unsigned integers, floats, durations | yes | yes | yes | yes |
| `[]string` | yes | comma-separated or JSON array | yes | yes |
| Other slices of scalar elements | no | comma-separated or JSON array | yes | non-nil values |
| Maps with string keys and scalar values | no | `key=value` pairs or JSON object | yes | non-nil values |
| Slices of structs, maps with composite values | no | JSON array or object | yes | non-nil values |
| Arrays | no | no | yes | non-nil values |

Use JSON arrays and objects when an environment value contains commas.

## Adapters

| Adapter            | Description                                                     | Example                                                |
|--------------------|-----------------------------------------------------------------|--------------------------------------------------------|
| `adapters/huma`    | OpenAPI 3.1 via [Huma](https://github.com/danielgtaylor/huma)   | [examples/adapters/huma](examples/adapters/huma)       |
| `adapters/zerolog` | Structured logging via [zerolog](https://github.com/rs/zerolog) | [examples/adapters/zerolog](examples/adapters/zerolog) |

## Extensions

| Extension                 | Description                                                                                    | Example                                                              |
|---------------------------|------------------------------------------------------------------------------------------------|----------------------------------------------------------------------|
| `extensions/autocert`     | Automatic TLS via [Let's Encrypt](https://letsencrypt.org/)                                    | [examples/extensions/autocert](examples/extensions/autocert)         |
| `extensions/http3`        | HTTP/3 support via [quic-go/quic-go](https://github.com/quic-go/quic-go)                       | [examples/extensions/http3](examples/extensions/http3)               |
| `extensions/webtransport` | WebTransport support via [quic-go/webtransport-go](https://github.com/quic-go/webtransport-go) | [examples/extensions/webtransport](examples/extensions/webtransport) |
| `extensions/websocket`    | WebSocket support via [gorilla/websocket](https://github.com/gorilla/websocket)                | [examples/extensions/websocket](examples/extensions/websocket)       |

## Middleware

| Middleware               | Description                                                           | Example                                                            |
|--------------------------|-----------------------------------------------------------------------|--------------------------------------------------------------------|
| `middleware/cache/redis` | Redis store for response caching                                      | [examples/middleware/cache](examples/middleware/cache)             |
| `middleware/compress/brotli` | Brotli codec                                                      | [examples/middleware/compress](examples/middleware/compress)       |
| `middleware/compress/zstd`   | Zstd codec                                                        | [examples/middleware/compress](examples/middleware/compress)       |
| `middleware/idempotency/redis` | Redis store for idempotency                                     | [examples/middleware/idempotency](examples/middleware/idempotency) |
| `middleware/jwtauth/jwx` | JWT support via [lestrrat-go/jwx](https://github.com/lestrrat-go/jwx) | [examples/middleware/jwtauth](examples/middleware/jwtauth)         |
| `middleware/ratelimit/redis`   | Redis store for distributed limits                              | [examples/middleware/ratelimit](examples/middleware/ratelimit)     |
| `middleware/tracer/otel` | OpenTelemetry tracer adapter                                          | [examples/middleware/tracer](examples/middleware/tracer)           |

Backend modules live under the interface they implement, so additional
backends can share the same parent path. The older `middleware/cache`,
`middleware/compress`, `middleware/idempotency`, `middleware/jwtauth`,
`middleware/ratelimit`, and `middleware/tracer` modules are deprecated
compatibility shims that forward to the leaves. The older `storage` module is
also a deprecated compatibility shim.

## SSE

| Module | Description | Example |
|---|---|---|
| `sse/redis` | Redis Pub/Sub broadcaster and Streams replayer for SSE | [examples/sse/redis](examples/sse/redis) |

## Storage

| Storage        | Description                                           |
|----------------|-------------------------------------------------------|
| `storage/redis` | Redis adapter implementing `zerohttp/storage.Storage` |

The older `storage` module remains available for compatibility.

## Structure

```
adapters/       # Interface adapters (logging, OpenAPI, etc.)
config/         # Configuration loading (TOML, environment, flags)
extensions/     # Protocol extensions (HTTP/3, WebTransport, etc.)
middleware/     # Pluggable middleware adapters
sse/            # SSE broadcast backends
storage/        # Storage adapters (Redis, etc.)
```

Each subdirectory is an independent Go module with its own `go.mod`.

## Releases

Modules are versioned independently with tags in the form `<module>/vX.Y.Z`, for example `middleware/cache/v1.0.2`. Pushing a tag runs that module's tests and creates a GitHub release. Tags are signed locally:

```bash
git tag -s middleware/cache/v1.0.2 -m "middleware/cache v1.0.2"
git push origin middleware/cache/v1.0.2
```

## Reference Implementations

The modules in this repository demonstrate how to integrate specific third-party libraries with zerohttp.

If you need to use a different library (e.g., zap instead of zerolog, or a different Redis client), **create your own module**. Copy the adapter code from this repo, modify it for your library, and maintain it in your own project or as a separate module.

The zerohttp core is intentionally minimal with zero dependencies. This contrib repo provides examples - you are encouraged to build and maintain your own adapters for your specific needs.

## License

MIT License - see [LICENSE](LICENSE) for details.
