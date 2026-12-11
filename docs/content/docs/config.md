---
title: Configuration
weight: 1
---

The `config` module loads application configuration from a TOML file,
environment variables, and command-line flags. It packages the conventions used
by the zerohttp starter and examples.

```shell
go get github.com/alexferl/zerohttp-contrib/config
```

## Precedence

Values are resolved in this order:

1. Command-line flags
2. Environment variables
3. Config file
4. Defaults

The config file is selected by `--config`, then `<APP>_CONFIG`, then a file
with the configured name and type's extension, searched in `.`, `/etc/<app>/`,
and `$HOME/.config/<app>/`. Only the configured type is searched, so a stray
`config.json` cannot replace `config.toml`. For YAML both `.yaml` and `.yml`
are accepted, `.yaml` is preferred, and an explicit file may use either
extension. An explicit file must have one of the accepted extensions.

Environment variables are read once during `Load`. Changing the environment
afterwards does not affect the loader.

## Explicit registration

Register flags and read values with the generic methods:

```go
loader := config.New("myservice")
loader.Value("addr", "server.addr", ":8080", "HTTP listen address")
loader.Value("metrics-enabled", "metrics.enabled", true, "enable Prometheus metrics")
loader.Slice("tags", "tags", []string{"api"}, "service tags")
loader.StringMap("labels", "labels", map[string]string{"env": "dev"}, "labels")

if err := loader.Load(); err != nil {
    if errors.Is(err, config.ErrHelp) {
        return
    }
    log.Fatal(err)
}

addr, err := loader.GetValue[string]("server.addr")
if err != nil {
    log.Fatal(err)
}
enabled, err := loader.GetValue[bool]("metrics.enabled")
tags, err := loader.GetSlice[string]("tags")
labels, err := loader.GetStringMap[string]("labels")
```

`Value`, `Slice`, and `StringMap` accept any of the supported scalar, slice
element, and map value types. Named types such as `type Port int` work too.

`Load` resolves and validates every registered value. It returns an error when
a flag, environment variable, or config file value does not fit the registered
type, for example `300` for an `int8` or a value out of range for a `uint8`.
The getters return the same errors for unregistered keys instead of silently
truncating.

## Struct registration

A struct drives flags and defaults through `mapstructure`, `flag`, and `usage`
tags:

```go
type Config struct {
    Server struct {
        Addr    string `mapstructure:"addr" flag:"addr" usage:"HTTP listen address"`
        Timeout int    `mapstructure:"timeout" flag:"server-timeout" usage:"request timeout"`
    } `mapstructure:"server"`
    Tags []string `mapstructure:"tags" flag:"-"`
}

cfg := Config{}
cfg.Server.Addr = ":8080"
cfg.Server.Timeout = 30
cfg.Tags = []string{"api"}

loader := config.New("myservice")
if err := loader.Register(&cfg); err != nil {
    log.Fatal(err)
}
if err := loader.Load(); err != nil {
    log.Fatal(err)
}
if err := loader.Unmarshal(&cfg); err != nil {
    log.Fatal(err)
}
```

Flag names default to the mapstructure key with dots and underscores replaced
by hyphens. `flag:"name"` overrides the name, `flag:"-"` skips the flag while
keeping the field's default, and `flag:"-"` on a nested struct skips flags for
the whole subtree. Explicit registrations can be mixed with `Register`; the
explicit registration for a key wins.

`Register` creates flags for supported scalars and collections. Fields without
a flag still participate in `Unmarshal`, including values from the config file
and environment. Nil pointer-to-struct subtrees are traversed using zero
values. `time.Time` fields accept RFC 3339 strings from the environment and
config file. Recursive struct types cannot be enumerated and are rejected with
an error.

## Environment variables

The environment prefix is the upper-cased application name. Dots in the config
key become underscores:

```shell
MYSERVICE_SERVER_ADDR=0.0.0.0:8080
MYSERVICE_METRICS_ENABLED=true
```

Slices use comma-separated values:

```shell
MYSERVICE_TAGS=api,worker
```

Maps use comma-separated `key=value` pairs:

```shell
MYSERVICE_LABELS=env=prod,tier=web
```

JSON arrays and objects are accepted for any slice or map, including composite
values, and allow commas inside values:

```shell
MYSERVICE_TAGS='["api","worker"]'
MYSERVICE_LABELS='{"env":"prod","tier":"web"}'
```

Both forms work with the generic getters as well as `Unmarshal`, and decoding
a struct does not change what the getters return.

## Computed defaults

`IsExplicit` reports whether a key came from a flag, environment variable, or
the config file rather than only from a default. Use it when one setting
depends on another:

```go
if !loader.IsExplicit("server.dev_mode") {
    cfg.Server.DevMode = isLoopback(cfg.Server.Addr)
}
```

## Typed methods

The typed registration methods (`String`, `Bool`, `Int`, `Int64`, `Uint`,
`Uint64`, `Float64`, `Duration`) and their getters (`GetString`, `GetBool`,
and so on) remain available as deprecated aliases of the generic methods. Use
the generic methods above in new code.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/config)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/config)
- [zerohttp-starter](https://github.com/alexferl/zerohttp-starter): a complete
  application using this loader.
