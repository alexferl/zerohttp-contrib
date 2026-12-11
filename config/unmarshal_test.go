package config

import (
	"strings"
	"testing"
	"time"
)

type testServerConfig struct {
	Addr              string `mapstructure:"addr"`
	TrustProxyHeaders bool   `mapstructure:"trust_proxy_headers"`
}

type testAuthConfig struct {
	JWTSecret string `mapstructure:"jwt_secret"`
}

type testTracerConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	ServiceName string `mapstructure:"service_name"`
}

type testRouteConfig struct {
	Name string `mapstructure:"name"`
	Path string `mapstructure:"path"`
}

type testEmbedded struct {
	Region string `mapstructure:"region"`
}

type testConfig struct {
	testEmbedded
	Server   testServerConfig  `mapstructure:"server"`
	Auth     testAuthConfig    `mapstructure:"auth"`
	Tracer   testTracerConfig  `mapstructure:"tracer"`
	Routes   []testRouteConfig `mapstructure:"routes"`
	Ignored  string            `mapstructure:"-"`
	Untagged string            `mapstructure:",omitempty"`
	Ptr      *int              `mapstructure:"ptr"`
	hidden   string
}

func TestUnmarshalBindsEnvironmentWithoutDefaults(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", `
[server]
addr = "127.0.0.1:1111"

[[routes]]
name = "users"
path = "/users"
`)
	t.Setenv("APP_AUTH_JWT_SECRET", "env-secret")
	t.Setenv("APP_SERVER_TRUST_PROXY_HEADERS", "true")
	t.Setenv("APP_TRACER_SERVICE_NAME", "env-service")

	l := New("app", WithArgs())
	l.String("addr", "server.addr", ":8080", "HTTP listen address")
	l.Bool("tracer-enabled", "tracer.enabled", false, "enable tracing")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	cfg := testConfig{hidden: "keep"}
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if cfg.hidden != "keep" {
		t.Errorf("hidden = %q, want untouched", cfg.hidden)
	}
	if cfg.Server.Addr != "127.0.0.1:1111" {
		t.Errorf("Server.Addr = %q", cfg.Server.Addr)
	}
	if !cfg.Server.TrustProxyHeaders {
		t.Error("TrustProxyHeaders = false, want env value true")
	}
	if cfg.Auth.JWTSecret != "env-secret" {
		t.Errorf("JWTSecret = %q, want env value", cfg.Auth.JWTSecret)
	}
	if cfg.Tracer.Enabled {
		t.Error("Tracer.Enabled = true, want default false")
	}
	if cfg.Tracer.ServiceName != "env-service" {
		t.Errorf("Tracer.ServiceName = %q, want env value", cfg.Tracer.ServiceName)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Name != "users" || cfg.Routes[0].Path != "/users" {
		t.Errorf("Routes = %+v", cfg.Routes)
	}
}

func TestUnmarshalUsesFlagDefault(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	l.String("tracer-service-name", "tracer.service_name", "default-service", "service name")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg testConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Tracer.ServiceName != "default-service" {
		t.Errorf("ServiceName = %q, want flag default", cfg.Tracer.ServiceName)
	}
}

func TestUnmarshalFlagOverridesEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_TRACER_SERVICE_NAME", "env-service")

	l := New("app", WithArgs("--tracer-service-name", "flag-service"))
	l.String("tracer-service-name", "tracer.service_name", "default-service", "service name")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg testConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Tracer.ServiceName != "flag-service" {
		t.Errorf("ServiceName = %q, want flag value", cfg.Tracer.ServiceName)
	}
}

type squashedConfig struct {
	Addr string `mapstructure:"addr"`
}

type squashOuter struct {
	Server squashedConfig `mapstructure:",squash"`
}

func TestUnmarshalSquash(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ADDR", "127.0.0.1:7777")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg squashOuter
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server.Addr != "127.0.0.1:7777" {
		t.Errorf("Addr = %q, want squashed env value", cfg.Server.Addr)
	}
}

type sliceEnvConfig struct {
	Cache struct {
		Vary []string `mapstructure:"vary"`
	} `mapstructure:"cache"`
	Numbers []int `mapstructure:"numbers"`
}

func TestUnmarshalBindsStringSliceEnvironment(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[cache]\nvary = [\"file-a\", \"file-b\"]\n")
	t.Setenv("APP_CACHE_VARY", "Accept-Encoding, Accept-Language")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg sliceEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Cache.Vary) != 2 ||
		cfg.Cache.Vary[0] != "Accept-Encoding" ||
		cfg.Cache.Vary[1] != "Accept-Language" {
		t.Errorf("Vary = %v, want environment values", cfg.Cache.Vary)
	}
}

func TestUnmarshalSliceFlagOverridesEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_CACHE_VARY", "env-a,env-b")

	l := New("app", WithArgs("--vary", "flag-a,flag-b"))
	l.StringSlice("vary", "cache.vary", nil, "vary headers")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg sliceEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Cache.Vary) != 2 || cfg.Cache.Vary[0] != "flag-a" || cfg.Cache.Vary[1] != "flag-b" {
		t.Errorf("Vary = %v, want flag values", cfg.Cache.Vary)
	}
}

func TestUnmarshalBindsNonStringSliceEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_NUMBERS", "1,2")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg sliceEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Numbers) != 2 || cfg.Numbers[0] != 1 || cfg.Numbers[1] != 2 {
		t.Errorf("Numbers = %v, want environment values", cfg.Numbers)
	}
}

type collectionEnvConfig struct {
	Ints      []int                    `mapstructure:"ints"`
	Floats    []float64                `mapstructure:"floats"`
	Bools     []bool                   `mapstructure:"bools"`
	Durations []time.Duration          `mapstructure:"durations"`
	Labels    map[string]string        `mapstructure:"labels"`
	Counts    map[string]int           `mapstructure:"counts"`
	Waits     map[string]time.Duration `mapstructure:"waits"`
	Routes    []testRouteConfig        `mapstructure:"routes"`
	Groups    map[string][]string      `mapstructure:"groups"`
}

func TestUnmarshalBindsCollectionEnvironment(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "ints = [9]\n\n[labels]\nfile = \"value\"\n")
	t.Setenv("APP_INTS", "1, 2")
	t.Setenv("APP_FLOATS", "1.5, 2.5")
	t.Setenv("APP_BOOLS", "true, false")
	t.Setenv("APP_DURATIONS", "1s, 2m")
	t.Setenv("APP_LABELS", "env=prod, tier=web")
	t.Setenv("APP_COUNTS", "x=1, y=2")
	t.Setenv("APP_WAITS", "fast=1s, slow=2m")
	t.Setenv("APP_ROUTES", "ignored")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if len(cfg.Ints) != 2 || cfg.Ints[0] != 1 || cfg.Ints[1] != 2 {
		t.Errorf("Ints = %v, want environment values", cfg.Ints)
	}
	if len(cfg.Floats) != 2 || cfg.Floats[0] != 1.5 || cfg.Floats[1] != 2.5 {
		t.Errorf("Floats = %v, want environment values", cfg.Floats)
	}
	if len(cfg.Bools) != 2 || !cfg.Bools[0] || cfg.Bools[1] {
		t.Errorf("Bools = %v, want environment values", cfg.Bools)
	}
	if len(cfg.Durations) != 2 || cfg.Durations[0] != time.Second || cfg.Durations[1] != 2*time.Minute {
		t.Errorf("Durations = %v, want environment values", cfg.Durations)
	}
	if cfg.Labels["env"] != "prod" || cfg.Labels["tier"] != "web" {
		t.Errorf("Labels = %v, want environment values", cfg.Labels)
	}
	if cfg.Counts["x"] != 1 || cfg.Counts["y"] != 2 {
		t.Errorf("Counts = %v, want environment values", cfg.Counts)
	}
	if cfg.Waits["fast"] != time.Second || cfg.Waits["slow"] != 2*time.Minute {
		t.Errorf("Waits = %v, want environment values", cfg.Waits)
	}
	if len(cfg.Routes) != 0 {
		t.Errorf("Routes = %v, want struct slices left alone", cfg.Routes)
	}
}

func TestUnmarshalBindsJSONCollectionEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_INTS", "[3, 4]")
	t.Setenv("APP_LABELS", `{"note":"a,b"}`)
	t.Setenv("APP_COUNTS", `{"x":5}`)
	t.Setenv("APP_ROUTES", `[{"name":"users","path":"/users"}]`)
	t.Setenv("APP_GROUPS", `{"admins":["alice","bob"]}`)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(cfg.Ints) != 2 || cfg.Ints[0] != 3 || cfg.Ints[1] != 4 {
		t.Errorf("Ints = %v, want JSON values", cfg.Ints)
	}
	if cfg.Labels["note"] != "a,b" {
		t.Errorf("Labels = %v, want JSON values", cfg.Labels)
	}
	if cfg.Counts["x"] != 5 {
		t.Errorf("Counts = %v, want JSON values", cfg.Counts)
	}
	if len(cfg.Routes) != 1 || cfg.Routes[0].Name != "users" || cfg.Routes[0].Path != "/users" {
		t.Errorf("Routes = %+v, want JSON values", cfg.Routes)
	}
	if len(cfg.Groups["admins"]) != 2 ||
		cfg.Groups["admins"][0] != "alice" ||
		cfg.Groups["admins"][1] != "bob" {
		t.Errorf("Groups = %v, want JSON values", cfg.Groups)
	}
}

func TestUnmarshalRejectsInvalidJSONCollectionEnvironment(t *testing.T) {
	t.Run("slice", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_INTS", "[1,")

		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		var cfg collectionEnvConfig
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "JSON array") {
			t.Fatalf("Unmarshal error = %v, want JSON array error", err)
		}
	})

	t.Run("map", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_LABELS", `{"a":`)

		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}
		var cfg collectionEnvConfig
		err := l.Unmarshal(&cfg)
		if err == nil || !strings.Contains(err.Error(), "JSON object") {
			t.Fatalf("Unmarshal error = %v, want JSON object error", err)
		}
	})
}

func TestUnmarshalRejectsInvalidMapEnvironment(t *testing.T) {
	isolate(t)
	t.Setenv("APP_LABELS", "not-a-pair")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "APP_LABELS") ||
		!strings.Contains(err.Error(), "key=value") {
		t.Fatalf("Unmarshal error = %v, want key=value error", err)
	}
}

func TestUnmarshalRejectsInvalidMapValue(t *testing.T) {
	isolate(t)
	t.Setenv("APP_COUNTS", "x=not-an-int")

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg collectionEnvConfig
	if err := l.Unmarshal(&cfg); err == nil {
		t.Fatal("Unmarshal succeeded with an invalid map value")
	}
}

func TestUnmarshalNonStructTarget(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var target string
	err := l.Unmarshal(&target)
	if err == nil || !strings.Contains(err.Error(), "unmarshal config") {
		t.Fatalf("Unmarshal error = %v, want non-struct target error", err)
	}
}

func TestUnmarshalTypedNilTarget(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var target *testConfig
	if err := l.Unmarshal(target); err == nil {
		t.Fatal("Unmarshal typed nil pointer succeeded")
	}
}

func TestUnmarshalNilTarget(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	err := l.Unmarshal(nil)
	if err == nil || !strings.Contains(err.Error(), "nil") {
		t.Fatalf("Unmarshal error = %v, want nil target error", err)
	}
}

func TestUnmarshalRejectsRecursiveTypes(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var cfg recursiveNode
	err := l.Unmarshal(&cfg)
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("Unmarshal error = %v, want recursive type error", err)
	}

	var mutual recursiveA
	err = l.Unmarshal(&mutual)
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("Unmarshal error = %v, want mutual recursion error", err)
	}
}

type timeConfig struct {
	Name string    `mapstructure:"name"`
	When time.Time `mapstructure:"when"`
}

func TestUnmarshalTime(t *testing.T) {
	t.Run("registered default", func(t *testing.T) {
		isolate(t)
		when := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
		cfg := timeConfig{Name: "default", When: when}
		l := New("app", WithArgs())
		if err := l.Register(&cfg); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var out timeConfig
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if !out.When.Equal(when) {
			t.Errorf("When = %v, want %v", out.When, when)
		}
	})

	t.Run("caller value is preserved", func(t *testing.T) {
		isolate(t)
		cfg := timeConfig{When: time.Time{}}
		l := New("app", WithArgs())
		if err := l.Register(&cfg); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		caller := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
		out := timeConfig{When: caller}
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if !out.When.Equal(caller) {
			t.Errorf("When = %v, want caller value preserved", out.When)
		}
	})

	t.Run("environment", func(t *testing.T) {
		isolate(t)
		t.Setenv("APP_WHEN", "2025-06-07T08:09:10Z")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var out timeConfig
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		want, _ := time.Parse(time.RFC3339, "2025-06-07T08:09:10Z")
		if !out.When.Equal(want) {
			t.Errorf("When = %v, want %v", out.When, want)
		}
	})

	t.Run("config file", func(t *testing.T) {
		dir := isolate(t)
		writeConfig(t, dir, "config.toml", "when = \"2025-06-07T08:09:10Z\"\n")
		l := New("app", WithArgs())
		if err := l.Load(); err != nil {
			t.Fatalf("Load: %v", err)
		}

		var out timeConfig
		if err := l.Unmarshal(&out); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		want, _ := time.Parse(time.RFC3339, "2025-06-07T08:09:10Z")
		if !out.When.Equal(want) {
			t.Errorf("When = %v, want %v", out.When, want)
		}
	})
}

func TestUnmarshalPreservesCallerDefaults(t *testing.T) {
	isolate(t)

	type defaultsConfig struct {
		Registered   string `mapstructure:"registered"`
		Unregistered string `mapstructure:"unregistered"`
	}

	// A zero struct registers zero defaults.
	cfg := defaultsConfig{}
	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	out := defaultsConfig{Registered: "caller-registered", Unregistered: "caller-unregistered"}
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if out.Registered != "caller-registered" {
		t.Errorf("Registered = %q, want caller value preserved", out.Registered)
	}
	if out.Unregistered != "caller-unregistered" {
		t.Errorf("Unregistered = %q, want caller value preserved", out.Unregistered)
	}
}
