# Configuration Example

This example shows the `config` module loading values from a TOML file,
environment variables, and flags, with the documented precedence: flags beat
environment variables, which beat the config file, which beats defaults.

## Running the Example

```bash
go run .
```

The output uses the values from `config.toml`:

```text
config file:  ./config.toml
addr:         :9090
read timeout: 10s
tags:         [api worker]
labels:       map[env:staging tier:web]
```

Override values with flags or a scalar environment variable:

```bash
go run . --addr :7070 --tags api,admin
CONFIGEXAMPLE_SERVER_ADDR=0.0.0.0:8080 go run .
```

Run `go run . --help` to see the registered flags.
