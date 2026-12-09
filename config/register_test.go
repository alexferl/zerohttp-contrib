package config

import (
	"strings"
	"testing"
)

type registerServerConfig struct {
	Addr           string `mapstructure:"addr" flag:"addr" usage:"HTTP listen address"`
	MetricsEnabled bool   `mapstructure:"metrics_enabled"`
	Ignored        string `mapstructure:"ignored" flag:"-"`
}

type registerTracerConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	ServiceName string `mapstructure:"service_name" flag:"tracer-service-name"`
}

type registerConfig struct {
	Server registerServerConfig `mapstructure:"server"`
	Tracer registerTracerConfig `mapstructure:"tracer"`
	Routes []testRouteConfig    `mapstructure:"routes"`
}

func TestRegisterFlagsAndDefaults(t *testing.T) {
	isolate(t)

	cfg := registerConfig{
		Server: registerServerConfig{Addr: ":8080", MetricsEnabled: true, Ignored: "x"},
		Tracer: registerTracerConfig{ServiceName: "app"},
	}

	l := New("app", WithArgs(
		"--addr", "127.0.0.1:9999",
		"--server-metrics-enabled=false",
		"--tracer-enabled",
	))
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var out registerConfig
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if out.Server.Addr != "127.0.0.1:9999" {
		t.Errorf("Addr = %q, want flag value", out.Server.Addr)
	}
	if out.Server.MetricsEnabled {
		t.Error("MetricsEnabled = true, want flag value false")
	}
	if out.Tracer.ServiceName != "app" {
		t.Errorf("ServiceName = %q, want struct default", out.Tracer.ServiceName)
	}
	if !out.Tracer.Enabled {
		t.Error("Enabled = false, want flag value true")
	}

	if l.FlagSet().Lookup("server-ignored") != nil {
		t.Error("flag --server-ignored registered for a flag:\"-\" field")
	}
	if l.FlagSet().Lookup("addr") == nil ||
		l.FlagSet().Lookup("server-metrics-enabled") == nil ||
		l.FlagSet().Lookup("tracer-service-name") == nil {
		t.Error("expected auto-registered flags are missing")
	}
}

func TestRegisterFileAndEnvPrecedence(t *testing.T) {
	dir := isolate(t)
	writeConfig(t, dir, "config.toml", "[server]\naddr = \"127.0.0.1:1111\"\n")
	t.Setenv("APP_TRACER_SERVICE_NAME", "env-service")

	cfg := registerConfig{
		Server: registerServerConfig{Addr: ":8080"},
		Tracer: registerTracerConfig{ServiceName: "app"},
	}

	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var out registerConfig
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if out.Server.Addr != "127.0.0.1:1111" {
		t.Errorf("Addr = %q, want file value", out.Server.Addr)
	}
	if out.Tracer.ServiceName != "env-service" {
		t.Errorf("ServiceName = %q, want env value", out.Tracer.ServiceName)
	}
}

func TestRegisterRejectsFlagConflict(t *testing.T) {
	isolate(t)

	cfg := registerConfig{Server: registerServerConfig{Addr: ":8080"}}
	l := New("app", WithArgs())
	l.FlagSet().Bool("addr", false, "app flag")

	err := l.Register(&cfg)
	if err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("Register error = %v, want flag conflict", err)
	}
}

func TestRegisterRejectsNonStruct(t *testing.T) {
	isolate(t)
	l := New("app", WithArgs())

	err := l.Register(42)
	if err == nil || !strings.Contains(err.Error(), "must be a struct") {
		t.Fatalf("Register error = %v, want struct requirement", err)
	}
	if err := l.Register(nil); err == nil {
		t.Fatal("Register(nil) succeeded")
	}
}
