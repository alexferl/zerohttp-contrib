package config

import (
	"strings"
	"testing"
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

func TestUnmarshalIgnoresNonStringSliceEnvironment(t *testing.T) {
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
	if len(cfg.Numbers) != 0 {
		t.Errorf("Numbers = %v, want file/default only", cfg.Numbers)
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
