---
title: zerolog
weight: 2
---

The zerolog adapter implements zerohttp's logger interface with
[zerolog](https://github.com/rs/zerolog).

```shell
go get github.com/alexferl/zerohttp-contrib/adapters/zerolog
```

## Usage

```go
import (
    "os"

    zh "github.com/alexferl/zerohttp"
    zclog "github.com/alexferl/zerohttp-contrib/adapters/zerolog"
    "github.com/rs/zerolog"
)

logger := zclog.New(
    zerolog.New(os.Stdout).
        Level(zerolog.InfoLevel).
        With().
        Timestamp().
        Caller().
        Logger(),
)

app := zh.New(zh.Config{Logger: logger})
```

Constructors:

- `New(zerolog.Logger) *Logger`: wrap an existing logger.
- `NewDefault() *Logger`: JSON output at the default level.
- `NewConsole() *Logger`: human-readable console output.
- `NewConsoleWithLevel(zerolog.Level) *Logger`: console output at a chosen
  level.

The wrapper forwards `Debug`, `Info`, `Warn`, `Error`, `Panic`, and `Fatal`,
along with `WithFields` and `WithContext`. `Unwrap` returns the underlying
`zerolog.Logger` when you need the full API.

## Reference

- [Example](https://github.com/alexferl/zerohttp-contrib/tree/master/examples/adapters/zerolog)
- [API reference](https://pkg.go.dev/github.com/alexferl/zerohttp-contrib/adapters/zerolog)
- [zerohttp logging interface](https://alexferl.github.io/zerohttp/docs/packages/log/)
