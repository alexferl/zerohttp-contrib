package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/pflag"
)

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("HOME", dir)

	for _, key := range []string{
		"APP_CONFIG",
		"APP_SERVER_ADDR",
		"APP_SERVER_TRUST_PROXY_HEADERS",
		"APP_METRICS_ENABLED",
		"APP_TRACER_ENABLED",
		"APP_TRACER_SERVICE_NAME",
		"APP_AUTH_JWT_SECRET",
		"APP_ORIGIN_URLS",
		"APP_CACHE_VARY",
		"APP_INTS",
		"APP_FLOATS",
		"APP_BOOLS",
		"APP_DURATIONS",
		"APP_LABELS",
		"APP_COUNTS",
		"APP_WAITS",
		"APP_ROUTES",
		"APP_GROUPS",
	} {
		t.Setenv(key, "")
	}

	return dir
}

func writeConfig(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func TestDefaults(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")
	l.Int("port", "server.port", 8080, "port")
	l.Duration("ttl", "cache.ttl", time.Minute, "cache TTL")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.GetString("server.addr"); got != ":8080" {
		t.Errorf("GetString = %q, want %q", got, ":8080")
	}
	if got := l.GetBool("metrics.enabled"); !got {
		t.Error("GetBool = false, want true")
	}
	if got := l.GetInt("server.port"); got != 8080 {
		t.Errorf("GetInt = %d, want 8080", got)
	}
	if got := l.GetDuration("cache.ttl"); got != time.Minute {
		t.Errorf("GetDuration = %v, want %v", got, time.Minute)
	}
	if got, want := l.EnvName("server.addr"), "APP_SERVER_ADDR"; got != want {
		t.Errorf("EnvName = %q, want %q", got, want)
	}
	if l.ConfigPath() != "" {
		t.Errorf("ConfigPath = %q, want empty", l.ConfigPath())
	}
}

func TestConfigFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:1111"

[metrics]
enabled = false
`)

	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.GetString("server.addr"); got != "127.0.0.1:1111" {
		t.Errorf("GetString = %q", got)
	}
	if l.GetBool("metrics.enabled") {
		t.Error("GetBool = true, want false from the file")
	}
	if l.ConfigPath() == "" {
		t.Error("ConfigPath is empty")
	}
}

func TestEnvOverridesFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:1111"

[metrics]
enabled = false
`)
	t.Setenv("APP_SERVER_ADDR", "127.0.0.1:2222")
	t.Setenv("APP_METRICS_ENABLED", "true")

	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.GetString("server.addr"); got != "127.0.0.1:2222" {
		t.Errorf("GetString = %q, want env value", got)
	}
	if !l.GetBool("metrics.enabled") {
		t.Error("GetBool = false, want env value true")
	}
}

func TestFlagOverridesEnvAndFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:1111"

[metrics]
enabled = false
`)
	t.Setenv("APP_SERVER_ADDR", "127.0.0.1:2222")
	t.Setenv("APP_METRICS_ENABLED", "true")

	l := New("app", WithArgs("--addr", "127.0.0.1:4444", "--metrics-enabled=false"))
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.GetString("server.addr"); got != "127.0.0.1:4444" {
		t.Errorf("GetString = %q, want flag value", got)
	}
	if l.GetBool("metrics.enabled") {
		t.Error("GetBool = true, want flag value false")
	}
}

func TestExplicitConfigPath(t *testing.T) {
	dir := isolate(t)
	path := writeConfig(t, dir, "custom.toml", "[server]\naddr = \"127.0.0.1:3333\"\n")

	l := New("app", WithArgs("--config", path))
	l.String("addr", "server.addr", ":8080", "HTTP listen address")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.GetString("server.addr"); got != "127.0.0.1:3333" {
		t.Errorf("GetString = %q", got)
	}
}

func TestConfigPathFromEnv(t *testing.T) {
	dir := isolate(t)
	path := writeConfig(t, dir, "custom.toml", "[server]\naddr = \"127.0.0.1:3333\"\n")
	t.Setenv("APP_CONFIG", path)

	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.GetString("server.addr"); got != "127.0.0.1:3333" {
		t.Errorf("GetString = %q", got)
	}
}

func TestHomeConfigSearch(t *testing.T) {
	dir := isolate(t)
	homeConfig := filepath.Join(dir, ".config", "app")
	if err := os.MkdirAll(homeConfig, 0o700); err != nil {
		t.Fatalf("create home config dir: %v", err)
	}
	writeConfig(t, homeConfig, "config.toml", "[server]\naddr = \"127.0.0.1:5555\"\n")

	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.GetString("server.addr"); got != "127.0.0.1:5555" {
		t.Errorf("GetString = %q", got)
	}
}

func TestHelp(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs("--help"))

	err := l.Load()
	if !errors.Is(err, ErrHelp) {
		t.Fatalf("Load error = %v, want ErrHelp", err)
	}
}

func TestRejectsNonTOMLConfig(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs("--config", "config.yaml"))

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), ".toml") {
		t.Fatalf("Load error = %v, want .toml extension error", err)
	}
}

func TestInvalidConfigFile(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "addr = [\n")

	l := New("app", WithArgs())
	if err := l.Load(); err == nil || !strings.Contains(err.Error(), "read config file") {
		t.Fatalf("Load error = %v, want read config file error", err)
	}
}

func TestMissingExplicitConfig(t *testing.T) {
	dir := isolate(t)
	l := New("app", WithArgs("--config", filepath.Join(dir, "missing.toml")))

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "read config file") {
		t.Fatalf("Load error = %v, want read error", err)
	}
}

func TestRejectsInvalidBool(t *testing.T) {
	isolate(t)
	t.Setenv("APP_METRICS_ENABLED", "not-a-bool")

	l := New("app", WithArgs())
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "metrics.enabled") {
		t.Fatalf("Load error = %v, want metrics.enabled parse error", err)
	}
}

func TestStringSlice(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[origin]\nurls = [\"http://a\", \"http://b\"]\n")

	l := New("app", WithArgs())
	l.StringSlice("origin-url", "origin.urls", nil, "origin URLs")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGetStringSlice(t, l, "origin.urls"); len(got) != 2 || got[0] != "http://a" || got[1] != "http://b" {
		t.Errorf("GetStringSlice = %v", got)
	}

	t.Setenv("APP_ORIGIN_URLS", "http://c, http://d")
	envLoader := New("app", WithArgs())
	envLoader.StringSlice("origin-url", "origin.urls", nil, "origin URLs")
	if err := envLoader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGetStringSlice(t, envLoader, "origin.urls"); len(got) != 2 || got[0] != "http://c" || got[1] != "http://d" {
		t.Errorf("GetStringSlice with env = %v", got)
	}

	// The environment is resolved once by Load.
	t.Setenv("APP_ORIGIN_URLS", "http://x,http://y")
	if got := mustGetStringSlice(t, envLoader, "origin.urls"); len(got) != 2 || got[0] != "http://c" || got[1] != "http://d" {
		t.Errorf("GetStringSlice changed after Load = %v", got)
	}

	flagLoader := New("app", WithArgs("--origin-url", "http://e,http://f"))
	flagLoader.StringSlice("origin-url", "origin.urls", nil, "origin URLs")
	if err := flagLoader.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGetStringSlice(t, flagLoader, "origin.urls"); len(got) != 2 || got[0] != "http://e" || got[1] != "http://f" {
		t.Errorf("GetStringSlice with flag = %v", got)
	}
}

func TestCustomSearchPaths(t *testing.T) {
	isolate(t)
	dir := t.TempDir()
	writeConfig(t, dir, "myconf.toml", "[server]\naddr = \"127.0.0.1:6666\"\n")

	l := New("app",
		WithArgs(),
		WithConfigName("myconf"),
		WithSearchPaths(dir),
	)
	l.String("addr", "server.addr", ":8080", "HTTP listen address")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.GetString("server.addr"); got != "127.0.0.1:6666" {
		t.Errorf("GetString = %q", got)
	}
}

func TestDuplicateKey(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.String("listen", "server.addr", ":8080", "duplicate")

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("Load error = %v, want duplicate key error", err)
	}
}

func TestExtraFlagsAndArgs(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs("--debug", "serve"))
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")
	l.FlagSet().Bool("debug", false, "enable debug endpoints")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	debug, err := l.FlagSet().GetBool("debug")
	if err != nil {
		t.Fatalf("GetBool: %v", err)
	}
	if !debug {
		t.Error("debug = false, want true from the app flag")
	}
	if args := l.Args(); len(args) != 1 || args[0] != "serve" {
		t.Errorf("Args = %v, want [serve]", args)
	}
}

func TestOptionsAndAccessors(t *testing.T) {
	isolate(t)

	l := New("my-service",
		WithArgs(),
		WithEnvPrefix("CUSTOM"),
		WithConfigName("settings"),
		WithConfigType("toml"),
		WithSearchPaths(t.TempDir()),
	)
	l.Int64("workers", "pool.workers", 4, "worker count")
	l.Float64("ratio", "pool.ratio", 1.25, "worker ratio")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.AppName(); got != "my-service" {
		t.Errorf("AppName = %q, want my-service", got)
	}
	if got := l.EnvPrefix(); got != "CUSTOM" {
		t.Errorf("EnvPrefix = %q, want CUSTOM", got)
	}
	if got, want := l.EnvName("pool.workers"), "CUSTOM_POOL_WORKERS"; got != want {
		t.Errorf("EnvName = %q, want %q", got, want)
	}
	if l.Viper() == nil {
		t.Error("Viper() = nil")
	}
	if got := l.Get("pool.workers"); got == nil {
		t.Error("Get(pool.workers) = nil")
	}
	if got := l.GetInt64("pool.workers"); got != 4 {
		t.Errorf("GetInt64 = %d, want 4", got)
	}
	if got := l.GetFloat64("pool.ratio"); got != 1.25 {
		t.Errorf("GetFloat64 = %v, want 1.25", got)
	}
	if !l.IsSet("pool.workers") {
		t.Error("IsSet(pool.workers) = false")
	}
	if l.IsSet("pool.missing") {
		t.Error("IsSet(pool.missing) = true")
	}
}

func TestIsExplicit(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[tracer]\nservice_name = \"file-service\"\n")
	t.Setenv("APP_METRICS_ADDR", "env-addr")

	l := New("app", WithArgs("--addr", "flag-addr"))
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.String("metrics-addr", "metrics.addr", "default-addr", "metrics listen address")
	l.String("tracer-service-name", "tracer.service_name", "default-service", "service name")
	l.String("untouched", "untouched", "default", "untouched")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	for _, key := range []string{"server.addr", "metrics.addr", "tracer.service_name"} {
		if !l.IsExplicit(key) {
			t.Errorf("IsExplicit(%q) = false, want true", key)
		}
	}
	if l.IsExplicit("untouched") {
		t.Error("IsExplicit(untouched) = true, want false for a default")
	}
}

func TestRejectsNonStringConfigFlag(t *testing.T) {
	isolate(t)

	fs := pflag.NewFlagSet("app", pflag.ContinueOnError)
	fs.Bool("config", false, "not a path")
	l := New("app", WithArgs(), WithFlagSet(fs))

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "must be a string") {
		t.Fatalf("Load error = %v, want string flag error", err)
	}
}

func TestWithFlagSet(t *testing.T) {
	isolate(t)

	fs := pflag.NewFlagSet("app", pflag.ContinueOnError)
	fs.Bool("debug", false, "enable debug endpoints")

	l := New("app", WithArgs("--debug"), WithFlagSet(fs))
	l.Bool("metrics-enabled", "metrics.enabled", true, "enable metrics")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	debug, err := fs.GetBool("debug")
	if err != nil {
		t.Fatalf("GetBool: %v", err)
	}
	if !debug {
		t.Error("debug = false, want true from the provided flag set")
	}
}

func TestEnvironmentResolvedOnce(t *testing.T) {
	isolate(t)
	t.Setenv("APP_SERVER_ADDR", "first")
	t.Setenv("APP_INTS", "1,2")

	l := New("app", WithArgs())
	l.Value("addr", "server.addr", "default", "")
	l.Slice("ints", "ints", []int(nil), "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	t.Setenv("APP_SERVER_ADDR", "second")
	t.Setenv("APP_INTS", "3,4")

	if got := mustGetValue[string](t, l, "server.addr"); got != "first" {
		t.Errorf("server.addr = %q, want the pre-Load value", got)
	}
	if got := mustGetSlice[int](t, l, "ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("ints = %v, want the pre-Load value", got)
	}
}

func TestDuplicateFlagReturnsError(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())
	l.Value("x", "a", "", "")
	l.Value("x", "b", "", "")

	err := l.Load()
	if err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("Load error = %v, want duplicate flag error instead of a panic", err)
	}
}

func TestConfigFileSelectionIsDeterministic(t *testing.T) {
	t.Run("ignores other extensions", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.json", `{"server":{"addr":"json"}}`)
		writeConfig(t, dir, "config.toml", "[server]\naddr = \"toml\"\n")

		l := New("app", WithArgs())
		l.Value("addr", "server.addr", "", "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetValue[string](t, l, "server.addr"); got != "toml" {
			t.Errorf("server.addr = %q, want the TOML file", got)
		}
		if filepath.Ext(l.ConfigPath()) != ".toml" {
			t.Errorf("ConfigPath = %q, want .toml", l.ConfigPath())
		}
	})

	t.Run("yaml accepts yml", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.yml", "server:\n  addr: yml\n")

		l := New("app", WithArgs("--config", path), WithConfigType("yaml"))
		l.Value("addr", "server.addr", "", "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetValue[string](t, l, "server.addr"); got != "yml" {
			t.Errorf("server.addr = %q", got)
		}
	})

	t.Run("yml type accepts yaml", func(t *testing.T) {
		dir := isolate(t)
		path := writeConfig(t, dir, "config.yaml", "server:\n  addr: yaml\n")

		l := New("app", WithArgs("--config", path), WithConfigType("yml"))
		l.Value("addr", "server.addr", "", "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetValue[string](t, l, "server.addr"); got != "yaml" {
			t.Errorf("server.addr = %q", got)
		}
	})

	t.Run("implicit yaml prefers yaml over yml", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.yaml", "server:\n  addr: yaml\n")
		writeConfig(t, dir, "config.yml", "server:\n  addr: yml\n")

		l := New("app", WithArgs(), WithConfigType("yaml"))
		l.Value("addr", "server.addr", "", "")
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if got := mustGetValue[string](t, l, "server.addr"); got != "yaml" {
			t.Errorf("server.addr = %q, want config.yaml", got)
		}
	})

	t.Run("extensionless explicit file is rejected", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config", "addr = \"x\"\n")

		l := New("app", WithArgs("--config", filepath.Join(dir, "config")))
		if err := l.Load(); err == nil || !strings.Contains(err.Error(), "extension") {
			t.Fatalf("Load error = %v, want extension error", err)
		}
	})
}

func TestKeyAndEnvironmentCollisions(t *testing.T) {
	t.Run("case-insensitive keys", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs())
		l.Value("upper", "Server.Addr", "", "")
		l.Value("lower", "server.addr", "", "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "already registered") {
			t.Fatalf("Load error = %v, want key collision", err)
		}
	})

	t.Run("environment names", func(t *testing.T) {
		isolate(t)
		l := New("app", WithArgs())
		l.Value("dotted", "a.b", "", "")
		l.Value("underscored", "a_b", "", "")

		err := l.Load()
		if err == nil || !strings.Contains(err.Error(), "share environment variable") {
			t.Fatalf("Load error = %v, want environment collision", err)
		}
	})
}

func TestSearchPathsExpandEnvironment(t *testing.T) {
	dir := isolate(t)
	configDir := filepath.Join(dir, "custom")
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	writeConfig(t, configDir, "config.toml", "[server]\naddr = \"expanded\"\n")
	t.Setenv("CONFIG_DIR", configDir)

	l := New("app", WithArgs(), WithSearchPaths("$CONFIG_DIR"))
	l.Value("addr", "server.addr", "", "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := mustGetValue[string](t, l, "server.addr"); got != "expanded" {
		t.Errorf("server.addr = %q", got)
	}
}
