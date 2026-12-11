package config

import (
	"strings"
	"testing"
	"time"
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

type registerScalarConfig struct {
	Str        string            `mapstructure:"str"`
	Bool       bool              `mapstructure:"bool"`
	Int        int               `mapstructure:"int"`
	Int8       int8              `mapstructure:"int8"`
	Int16      int16             `mapstructure:"int16"`
	Int32      int32             `mapstructure:"int32"`
	Int64      int64             `mapstructure:"int64"`
	Uint       uint              `mapstructure:"uint"`
	Uint64     uint64            `mapstructure:"uint64"`
	Float32    float32           `mapstructure:"float32"`
	Float64    float64           `mapstructure:"float64"`
	Duration   time.Duration     `mapstructure:"duration"`
	List       []string          `mapstructure:"list"`
	Pointer    *int              `mapstructure:"pointer"`
	NilPointer *string           `mapstructure:"nil_pointer"`
	Structs    []testRouteConfig `mapstructure:"structs"`
	hidden     string
}

func TestRegisterScalarKinds(t *testing.T) {
	isolate(t)

	pointer := 7
	cfg := registerScalarConfig{
		Str:        "value",
		Bool:       true,
		Int:        1,
		Int8:       2,
		Int16:      3,
		Int32:      4,
		Int64:      5,
		Uint:       6,
		Uint64:     7,
		Float32:    1.5,
		Float64:    2.5,
		Duration:   3 * time.Second,
		List:       []string{"a", "b"},
		Pointer:    &pointer,
		NilPointer: nil,
		Structs:    []testRouteConfig{{Name: "users"}},
		hidden:     "skip",
	}

	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	for _, name := range []string{
		"str", "bool", "int", "int8", "int16", "int32", "int64",
		"uint", "uint64", "float32", "float64", "duration", "list", "pointer",
	} {
		if l.FlagSet().Lookup(name) == nil {
			t.Errorf("flag --%s is missing", name)
		}
	}
	for _, name := range []string{"nil-pointer", "structs", "hidden"} {
		if l.FlagSet().Lookup(name) != nil {
			t.Errorf("flag --%s registered for a field that should be skipped", name)
		}
	}

	if got := l.GetInt64("pointer"); got != 7 {
		t.Errorf("pointer = %d, want 7", got)
	}
	if got := l.GetUint("uint"); got != 6 {
		t.Errorf("uint = %d, want 6", got)
	}
	if got := l.GetUint64("uint64"); got != 7 {
		t.Errorf("uint64 = %d, want 7", got)
	}
	if got := l.GetFloat64("float32"); got != 1.5 {
		t.Errorf("float32 = %v, want 1.5", got)
	}
	if got := l.GetDuration("duration"); got != 3*time.Second {
		t.Errorf("duration = %v, want 3s", got)
	}
	if got := mustGetStringSlice(t, l, "list"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("list = %v, want [a b]", got)
	}

	var out registerScalarConfig
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if len(out.Structs) != 1 || out.Structs[0].Name != "users" {
		t.Errorf("Structs = %+v, want composite default", out.Structs)
	}
}

func TestRegisterSquash(t *testing.T) {
	isolate(t)

	type inner struct {
		Region string `mapstructure:"region"`
	}
	type outer struct {
		Inner inner `mapstructure:",squash"`
	}

	cfg := outer{Inner: inner{Region: "eu"}}
	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if l.FlagSet().Lookup("region") == nil {
		t.Error("flag --region is missing for a squashed field")
	}
}

func TestRegisterKeepsExplicitRegistration(t *testing.T) {
	isolate(t)

	cfg := registerConfig{Server: registerServerConfig{Addr: ":8080"}}
	l := New("app", WithArgs())
	l.String("custom-addr", "server.addr", ":9999", "explicit registration")

	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if l.FlagSet().Lookup("addr") != nil {
		t.Error("flag --addr registered despite an explicit registration for the key")
	}
	if got := l.GetString("server.addr"); got != ":9999" {
		t.Errorf("server.addr = %q, want explicit default", got)
	}
}

func TestRegisterNilPointer(t *testing.T) {
	isolate(t)

	var cfg *registerConfig
	l := New("app", WithArgs())

	err := l.Register(cfg)
	if err == nil || !strings.Contains(err.Error(), "nil register target") {
		t.Fatalf("Register error = %v, want nil target error", err)
	}
}

type registerSkippedNested struct {
	Count   int  `mapstructure:"count"`
	Enabled bool `mapstructure:"enabled"`
}

type registerSkippedKinds struct {
	Int8     int8              `mapstructure:"int8"`
	Int16    int16             `mapstructure:"int16"`
	Int32    int32             `mapstructure:"int32"`
	Int64    int64             `mapstructure:"int64"`
	Uint     uint              `mapstructure:"uint"`
	Uint64   uint64            `mapstructure:"uint64"`
	Float32  float32           `mapstructure:"float32"`
	Float64  float64           `mapstructure:"float64"`
	Duration time.Duration     `mapstructure:"duration"`
	Numbers  []int             `mapstructure:"numbers"`
	Labels   map[string]string `mapstructure:"labels"`
}

type registerSkippedConfig struct {
	Value  string                `mapstructure:"value" flag:"-"`
	List   []string              `mapstructure:"list" flag:"-"`
	Nested registerSkippedNested `mapstructure:"nested" flag:"-"`
	Kinds  registerSkippedKinds  `mapstructure:"kinds" flag:"-"`
}

func TestRegisterSkippedFieldsKeepDefaults(t *testing.T) {
	isolate(t)

	cfg := registerSkippedConfig{
		Value:  "default-value",
		List:   []string{"a", "b"},
		Nested: registerSkippedNested{Count: 3, Enabled: true},
		Kinds: registerSkippedKinds{
			Int8:     1,
			Int16:    2,
			Int32:    3,
			Int64:    4,
			Uint:     5,
			Uint64:   6,
			Float32:  1.5,
			Float64:  2.5,
			Duration: 3 * time.Second,
			Numbers:  []int{1, 2},
			Labels:   map[string]string{"a": "b"},
		},
	}

	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	var out registerSkippedConfig
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if out.Value != "default-value" {
		t.Errorf("Value = %q, want default", out.Value)
	}
	if len(out.List) != 2 || out.List[0] != "a" || out.List[1] != "b" {
		t.Errorf("List = %v, want default", out.List)
	}
	if out.Nested.Count != 3 || !out.Nested.Enabled {
		t.Errorf("Nested = %+v, want defaults", out.Nested)
	}
	if out.Kinds.Int8 != 1 || out.Kinds.Int16 != 2 || out.Kinds.Int32 != 3 || out.Kinds.Int64 != 4 ||
		out.Kinds.Uint != 5 || out.Kinds.Uint64 != 6 ||
		out.Kinds.Float32 != 1.5 || out.Kinds.Float64 != 2.5 ||
		out.Kinds.Duration != 3*time.Second {
		t.Errorf("Kinds = %+v, want scalar defaults", out.Kinds)
	}
	if len(out.Kinds.Numbers) != 2 || out.Kinds.Numbers[0] != 1 || out.Kinds.Numbers[1] != 2 {
		t.Errorf("Numbers = %v, want defaults", out.Kinds.Numbers)
	}
	if out.Kinds.Labels["a"] != "b" {
		t.Errorf("Labels = %v, want defaults", out.Kinds.Labels)
	}

	for _, name := range []string{"value", "list", "nested-count", "nested-enabled", "kinds-uint"} {
		if l.FlagSet().Lookup(name) != nil {
			t.Errorf("flag --%s registered for a skipped field", name)
		}
	}
}

func TestRegisterSkippedFieldKeepsExplicitRegistration(t *testing.T) {
	isolate(t)

	cfg := registerSkippedConfig{Value: "struct-default"}
	l := New("app", WithArgs())
	l.String("custom", "value", "explicit-default", "explicit")

	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.GetString("value"); got != "explicit-default" {
		t.Errorf("value = %q, want explicit default", got)
	}
}

type RegisterEmbeddedInt int

type registerEmbeddedConfig struct {
	RegisterEmbeddedInt
}

func TestRegisterSkipsAnonymousScalar(t *testing.T) {
	isolate(t)

	cfg := registerEmbeddedConfig{RegisterEmbeddedInt: 3}
	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if l.FlagSet().Lookup("") != nil {
		t.Error("flag with an empty name was registered")
	}
}

type registerPointerNested struct {
	Addr string `mapstructure:"addr"`
	Port int    `mapstructure:"port"`
}

type registerPointerConfig struct {
	Server *registerPointerNested `mapstructure:"server"`
}

func TestRegisterNilPointerStruct(t *testing.T) {
	isolate(t)

	cfg := registerPointerConfig{}
	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}
	for _, name := range []string{"server-addr", "server-port"} {
		if l.FlagSet().Lookup(name) == nil {
			t.Errorf("flag --%s is missing for a nil pointer subtree", name)
		}
	}
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := l.Unmarshal(&cfg); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if cfg.Server == nil {
		t.Fatal("Server = nil after Unmarshal")
	}
	if cfg.Server.Addr != "" || cfg.Server.Port != 0 {
		t.Errorf("Server = %+v, want zero defaults", *cfg.Server)
	}
}

type registerCollectionConfig struct {
	Strings   []string                 `mapstructure:"strings"`
	Bools     []bool                   `mapstructure:"bools"`
	Ints      []int                    `mapstructure:"ints"`
	Int32s    []int32                  `mapstructure:"int32s"`
	Int64s    []int64                  `mapstructure:"int64s"`
	Uints     []uint                   `mapstructure:"uints"`
	Float32s  []float32                `mapstructure:"float32s"`
	Float64s  []float64                `mapstructure:"float64s"`
	Durations []time.Duration          `mapstructure:"durations"`
	Labels    map[string]string        `mapstructure:"labels"`
	Counts    map[string]int           `mapstructure:"counts"`
	BigCounts map[string]int64         `mapstructure:"big_counts"`
	Waits     map[string]time.Duration `mapstructure:"waits"`
	Groups    map[string][]string      `mapstructure:"groups"`
	ByID      map[int]string           `mapstructure:"by_id"`
	Array     [2]string                `mapstructure:"array"`
}

func TestRegisterCollections(t *testing.T) {
	isolate(t)

	cfg := registerCollectionConfig{
		Strings:   []string{"a", "b"},
		Bools:     []bool{true, false},
		Ints:      []int{1, 2},
		Int32s:    []int32{3, 4},
		Int64s:    []int64{5, 6},
		Uints:     []uint{7, 8},
		Float32s:  []float32{1.5, 2.5},
		Float64s:  []float64{3.5, 4.5},
		Durations: []time.Duration{time.Second, 2 * time.Minute},
		Labels:    map[string]string{"a": "b"},
		Counts:    map[string]int{"x": 1},
		BigCounts: map[string]int64{"y": 2},
		Waits:     map[string]time.Duration{"fast": time.Second},
		Groups:    map[string][]string{"admins": {"alice"}},
		ByID:      map[int]string{1: "one"},
		Array:     [2]string{"x", "y"},
	}

	l := New("app", WithArgs())
	if err := l.Register(&cfg); err != nil {
		t.Fatalf("Register: %v", err)
	}

	for _, name := range []string{
		"strings", "bools", "ints", "int32s", "int64s", "uints",
		"float32s", "float64s", "durations", "labels", "counts", "big-counts",
	} {
		if l.FlagSet().Lookup(name) == nil {
			t.Errorf("flag --%s is missing", name)
		}
	}
	for _, name := range []string{"waits", "groups", "by-id", "array"} {
		if l.FlagSet().Lookup(name) != nil {
			t.Errorf("flag --%s registered for a field without a flag", name)
		}
	}

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	var out registerCollectionConfig
	if err := l.Unmarshal(&out); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if len(out.Ints) != 2 || out.Ints[0] != 1 || out.Ints[1] != 2 {
		t.Errorf("Ints = %v", out.Ints)
	}
	if len(out.Int32s) != 2 || out.Int32s[0] != 3 || out.Int32s[1] != 4 {
		t.Errorf("Int32s = %v", out.Int32s)
	}
	if len(out.Int64s) != 2 || out.Int64s[0] != 5 || out.Int64s[1] != 6 {
		t.Errorf("Int64s = %v", out.Int64s)
	}
	if len(out.Durations) != 2 || out.Durations[0] != time.Second || out.Durations[1] != 2*time.Minute {
		t.Errorf("Durations = %v", out.Durations)
	}
	if out.Labels["a"] != "b" || out.Counts["x"] != 1 || out.BigCounts["y"] != 2 {
		t.Errorf("maps = %v %v %v", out.Labels, out.Counts, out.BigCounts)
	}
	if out.Waits["fast"] != time.Second {
		t.Errorf("Waits = %v", out.Waits)
	}
	if len(out.Groups["admins"]) != 1 || out.Groups["admins"][0] != "alice" {
		t.Errorf("Groups = %v", out.Groups)
	}
	if out.ByID[1] != "one" || out.Array[0] != "x" || out.Array[1] != "y" {
		t.Errorf("ByID = %v, Array = %v", out.ByID, out.Array)
	}

	if got := mustGetSlice[int](t, l, "ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("GetSlice(ints) = %v", got)
	}
	if got := mustGetStringMap[time.Duration](t, l, "waits"); got["fast"] != time.Second {
		t.Errorf("GetStringMap(waits) = %v", got)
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

type recursiveNode struct {
	Name  string         `mapstructure:"name"`
	Child *recursiveNode `mapstructure:"child"`
}

type recursiveA struct {
	B *recursiveB `mapstructure:"b"`
}

type recursiveB struct {
	A *recursiveA `mapstructure:"a"`
}

func TestRegisterRejectsRecursiveTypes(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	err := l.Register(&recursiveNode{})
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("Register error = %v, want recursive type error", err)
	}

	l = New("app", WithArgs())
	err = l.Register(&recursiveA{})
	if err == nil || !strings.Contains(err.Error(), "recursive") {
		t.Fatalf("Register error = %v, want mutual recursion error", err)
	}
}
