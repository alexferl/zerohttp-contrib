package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cast"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// ErrHelp is returned by Load when the user passes --help or -h.
var ErrHelp = pflag.ErrHelp

// Option configures a Loader.
type Option func(*Loader)

// WithEnvPrefix overrides the environment variable prefix. The default is the
// upper-cased application name.
func WithEnvPrefix(prefix string) Option {
	return func(l *Loader) { l.envPrefix = prefix }
}

// WithConfigName sets the config file name without an extension. The default
// is "config".
func WithConfigName(name string) Option {
	return func(l *Loader) { l.configName = name }
}

// WithConfigType sets the config file type. The default is "toml".
func WithConfigType(typ string) Option {
	return func(l *Loader) { l.configType = typ }
}

// WithSearchPaths replaces the config file search paths. The defaults are ".",
// "/etc/<app>/", and "$HOME/.config/<app>".
func WithSearchPaths(paths ...string) Option {
	return func(l *Loader) { l.searchPaths = append([]string(nil), paths...) }
}

// WithArgs sets the command-line arguments, excluding the program name. The
// default is os.Args[1:]. It is mainly useful in tests.
func WithArgs(args ...string) Option {
	return func(l *Loader) { l.args = append([]string(nil), args...) }
}

// WithFlagSet uses fs instead of a new flag set named after the application.
// The loader adds a --config flag when fs does not already define one. An
// existing --config flag must be a string flag; the loader reads it as the
// config file path.
func WithFlagSet(fs *pflag.FlagSet) Option {
	return func(l *Loader) { l.fs = fs }
}

type valueKind int

const (
	kindString valueKind = iota
	kindBool
	kindInt
	kindInt64
	kindUint
	kindUint64
	kindFloat64
	kindDuration
	kindStringSlice
	kindCollection
	kindMap
)

// Scalar is the set of scalar types accepted by Value and GetValue.
type Scalar interface {
	~string | ~bool |
		~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// SliceElement is the set of element types accepted by Slice and GetSlice.
type SliceElement interface {
	~string | ~bool | ~int | ~int32 | ~int64 | ~uint | ~float32 | ~float64
}

// MapElement is the set of value types accepted by StringMap and GetStringMap.
type MapElement interface {
	~string | ~int | ~int64
}

type keySpec struct {
	flag string
	kind valueKind
}

// Loader reads configuration from a TOML file, environment variables, and
// flags, and exposes the effective values.
//
// Flags override environment variables, environment variables override the
// config file, and the config file overrides defaults. A Loader is configured
// and loaded once at startup; it is not safe for concurrent use.
type Loader struct {
	appName     string
	envPrefix   string
	configName  string
	configType  string
	searchPaths []string
	args        []string
	fs          *pflag.FlagSet
	v           *viper.Viper

	specs map[string]keySpec
	err   error

	configPath string
}

// New returns a Loader for appName.
func New(appName string, opts ...Option) *Loader {
	l := &Loader{
		appName:     appName,
		envPrefix:   strings.ToUpper(appName),
		configName:  "config",
		configType:  "toml",
		searchPaths: []string{".", "/etc/" + appName + "/", "$HOME/.config/" + appName},
		args:        os.Args[1:],
		specs:       make(map[string]keySpec),
	}
	for _, opt := range opts {
		opt(l)
	}

	if l.fs == nil {
		l.fs = pflag.NewFlagSet(appName, pflag.ContinueOnError)
	}
	if l.fs.Lookup("config") == nil {
		l.fs.String("config", "", "path to config file")
	}

	l.v = viper.New()
	l.v.SetConfigType(l.configType)
	l.v.SetEnvPrefix(l.envPrefix)
	l.v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	l.v.AutomaticEnv()

	return l
}

// AppName returns the application name.
func (l *Loader) AppName() string { return l.appName }

// EnvPrefix returns the environment variable prefix.
func (l *Loader) EnvPrefix() string { return l.envPrefix }

// EnvName returns the environment variable name for a config key.
func (l *Loader) EnvName(key string) string {
	return l.envPrefix + "_" + strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
}

// FlagSet returns the loader's flag set.
func (l *Loader) FlagSet() *pflag.FlagSet { return l.fs }

// Args returns the positional arguments left after flag parsing. It is
// populated by Load.
func (l *Loader) Args() []string { return l.fs.Args() }

// Viper returns the underlying viper instance for settings not covered by the
// typed methods.
func (l *Loader) Viper() *viper.Viper { return l.v }

// ConfigPath returns the path of the config file that was read, or an empty
// string when no file was found. It is populated by Load.
func (l *Loader) ConfigPath() string { return l.configPath }

// Value registers a scalar flag and its config key. T is one of the types in
// Scalar. time.Duration uses duration syntax such as 1s.
func (l *Loader) Value[T Scalar](flag, key string, def T, usage string) {
	rt := reflect.TypeFor[T]()
	rv := reflect.ValueOf(def)
	switch rt.Kind() {
	case reflect.String:
		l.fs.String(flag, rv.String(), usage)
		l.bind(flag, key, kindString, rv.String())
	case reflect.Bool:
		l.fs.Bool(flag, rv.Bool(), usage)
		l.bind(flag, key, kindBool, rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		value := int(rv.Int())
		l.fs.Int(flag, value, usage)
		l.bind(flag, key, kindInt, value)
	case reflect.Int64:
		if rt == durationType {
			value := time.Duration(rv.Int())
			l.fs.Duration(flag, value, usage)
			l.bind(flag, key, kindDuration, value)
		} else {
			value := rv.Int()
			l.fs.Int64(flag, value, usage)
			l.bind(flag, key, kindInt64, value)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		value := uint(rv.Uint())
		l.fs.Uint(flag, value, usage)
		l.bind(flag, key, kindUint, value)
	case reflect.Uint64:
		value := rv.Uint()
		l.fs.Uint64(flag, value, usage)
		l.bind(flag, key, kindUint64, value)
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		l.fs.Float64(flag, value, usage)
		l.bind(flag, key, kindFloat64, value)
	}
}

// TODO(v2): remove the typed scalar methods and getters covered by Value and
// GetValue.

// String registers a string flag and its config key.
//
// Deprecated: use Value[string] instead.
func (l *Loader) String(flag, key, def, usage string) {
	l.fs.String(flag, def, usage)
	l.bind(flag, key, kindString, def)
}

// Bool registers a boolean flag and its config key.
//
// Deprecated: use Value[bool] instead.
func (l *Loader) Bool(flag, key string, def bool, usage string) {
	l.fs.Bool(flag, def, usage)
	l.bind(flag, key, kindBool, def)
}

// Int registers an integer flag and its config key.
//
// Deprecated: use Value[int] instead.
func (l *Loader) Int(flag, key string, def int, usage string) {
	l.fs.Int(flag, def, usage)
	l.bind(flag, key, kindInt, def)
}

// Int64 registers a 64-bit integer flag and its config key.
//
// Deprecated: use Value[int64] instead.
func (l *Loader) Int64(flag, key string, def int64, usage string) {
	l.fs.Int64(flag, def, usage)
	l.bind(flag, key, kindInt64, def)
}

// Uint registers an unsigned integer flag and its config key.
//
// Deprecated: use Value[uint] instead.
func (l *Loader) Uint(flag, key string, def uint, usage string) {
	l.fs.Uint(flag, def, usage)
	l.bind(flag, key, kindUint, def)
}

// Uint64 registers a 64-bit unsigned integer flag and its config key.
//
// Deprecated: use Value[uint64] instead.
func (l *Loader) Uint64(flag, key string, def uint64, usage string) {
	l.fs.Uint64(flag, def, usage)
	l.bind(flag, key, kindUint64, def)
}

// Float64 registers a floating-point flag and its config key.
//
// Deprecated: use Value[float64] instead.
func (l *Loader) Float64(flag, key string, def float64, usage string) {
	l.fs.Float64(flag, def, usage)
	l.bind(flag, key, kindFloat64, def)
}

// Duration registers a duration flag and its config key.
//
// Deprecated: use Value[time.Duration] instead.
func (l *Loader) Duration(flag, key string, def time.Duration, usage string) {
	l.fs.Duration(flag, def, usage)
	l.bind(flag, key, kindDuration, def)
}

// StringSlice registers a comma-separated string slice flag and its config
// key.
func (l *Loader) StringSlice(flag, key string, def []string, usage string) {
	l.fs.StringSlice(flag, def, usage)
	l.bind(flag, key, kindStringSlice, def)
}

// Slice registers a comma-separated slice flag and its config key. T is one of
// the types in SliceElement. []time.Duration uses duration syntax such as 1s.
func (l *Loader) Slice[T SliceElement](flag, key string, def []T, usage string) {
	rt := reflect.TypeFor[T]()
	rv := reflect.ValueOf(def)
	switch rt.Kind() {
	case reflect.String:
		values := make([]string, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).String()
		}
		l.fs.StringSlice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	case reflect.Bool:
		values := make([]bool, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).Bool()
		}
		l.fs.BoolSlice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	case reflect.Int:
		values := make([]int, rv.Len())
		for i := range values {
			values[i] = int(rv.Index(i).Int())
		}
		l.fs.IntSlice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	case reflect.Int32:
		values := make([]int32, rv.Len())
		for i := range values {
			values[i] = int32(rv.Index(i).Int())
		}
		l.fs.Int32Slice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	case reflect.Int64:
		if rt == durationType {
			values := make([]time.Duration, rv.Len())
			for i := range values {
				values[i] = time.Duration(rv.Index(i).Int())
			}
			l.fs.DurationSlice(flag, values, usage)
			l.bind(flag, key, kindCollection, values)
		} else {
			values := make([]int64, rv.Len())
			for i := range values {
				values[i] = rv.Index(i).Int()
			}
			l.fs.Int64Slice(flag, values, usage)
			l.bind(flag, key, kindCollection, values)
		}
	case reflect.Uint:
		values := make([]uint, rv.Len())
		for i := range values {
			values[i] = uint(rv.Index(i).Uint())
		}
		l.fs.UintSlice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	case reflect.Float32:
		values := make([]float32, rv.Len())
		for i := range values {
			values[i] = float32(rv.Index(i).Float())
		}
		l.fs.Float32Slice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	case reflect.Float64:
		values := make([]float64, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).Float()
		}
		l.fs.Float64Slice(flag, values, usage)
		l.bind(flag, key, kindCollection, values)
	}
}

// StringMap registers a string-keyed map flag and its config key. T is one of
// the types in MapElement. time.Duration values have no flag and are left to
// the config file, environment, or default.
func (l *Loader) StringMap[T MapElement](flag, key string, def map[string]T, usage string) {
	rt := reflect.TypeFor[T]()
	rv := reflect.ValueOf(def)
	switch rt.Kind() {
	case reflect.String:
		values := make(map[string]string, rv.Len())
		for _, k := range rv.MapKeys() {
			values[k.String()] = rv.MapIndex(k).String()
		}
		l.fs.StringToString(flag, values, usage)
		l.bind(flag, key, kindMap, values)
	case reflect.Int:
		values := make(map[string]int, rv.Len())
		for _, k := range rv.MapKeys() {
			values[k.String()] = int(rv.MapIndex(k).Int())
		}
		l.fs.StringToInt(flag, values, usage)
		l.bind(flag, key, kindMap, values)
	case reflect.Int64:
		if rt == durationType {
			if def != nil {
				l.v.SetDefault(key, def)
			}
			return
		}
		values := make(map[string]int64, rv.Len())
		for _, k := range rv.MapKeys() {
			values[k.String()] = rv.MapIndex(k).Int()
		}
		l.fs.StringToInt64(flag, values, usage)
		l.bind(flag, key, kindMap, values)
	}
}

func (l *Loader) bind(flag, key string, kind valueKind, def any) {
	if existing, ok := l.specs[key]; ok && existing.flag != flag {
		l.err = errors.Join(l.err,
			fmt.Errorf("config key %q is already registered by flag %q", key, existing.flag))
		return
	}

	f := l.fs.Lookup(flag)
	if f == nil {
		l.err = errors.Join(l.err, fmt.Errorf("flag %q is not registered", flag))
		return
	}

	l.specs[key] = keySpec{flag: flag, kind: kind}
	l.v.SetDefault(key, def)
	if err := l.v.BindPFlag(key, f); err != nil {
		l.err = errors.Join(l.err, fmt.Errorf("bind %s to --%s: %w", key, flag, err))
	}
}

// Load parses the flags, reads the config file, and validates registered
// boolean values. Values remain available through the Get methods.
//
// The config file is selected by --config, then <PREFIX>_CONFIG, then a file
// named after WithConfigName in the configured search paths. An explicit file
// must have the configured extension. A missing searched file is ignored.
func (l *Loader) Load() error {
	if l.err != nil {
		return l.err
	}

	if err := l.fs.Parse(l.args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	if f := l.fs.Lookup("config"); f != nil && f.Value.Type() != "string" {
		return fmt.Errorf("--config flag must be a string")
	}
	path, _ := l.fs.GetString("config")
	if path == "" {
		path = os.Getenv(l.envPrefix + "_CONFIG")
	}

	if path != "" {
		ext := "." + strings.ToLower(l.configType)
		if strings.ToLower(filepath.Ext(path)) != ext {
			return fmt.Errorf("config file %q must have a %s extension", path, ext)
		}
		l.v.SetConfigFile(path)
		if err := l.v.ReadInConfig(); err != nil {
			return fmt.Errorf("read config file %q: %w", path, err)
		}
	} else {
		l.v.SetConfigName(l.configName)
		for _, searchPath := range l.searchPaths {
			l.v.AddConfigPath(searchPath)
		}
		if err := l.v.ReadInConfig(); err != nil {
			if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); !ok {
				return fmt.Errorf("read config file: %w", err)
			}
		}
	}

	l.configPath = l.v.ConfigFileUsed()

	for key, spec := range l.specs {
		if spec.kind != kindBool {
			continue
		}
		if _, err := strconv.ParseBool(l.v.GetString(key)); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	}

	return nil
}

// TODO(v2): rename Get to Raw and reserve Get for generic typed access.

// Get returns the effective value for key.
func (l *Loader) Get(key string) any { return l.v.Get(key) }

// GetValue returns the effective scalar value for key. T is one of the types in
// Scalar.
func (l *Loader) GetValue[T Scalar](key string) T {
	rt := reflect.TypeFor[T]()
	if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
		var value any
		switch rt.Kind() {
		case reflect.String:
			value, _ = l.fs.GetString(spec.flag)
		case reflect.Bool:
			value, _ = l.fs.GetBool(spec.flag)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
			value, _ = l.fs.GetInt(spec.flag)
		case reflect.Int64:
			if rt == durationType {
				value, _ = l.fs.GetDuration(spec.flag)
			} else {
				value, _ = l.fs.GetInt64(spec.flag)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
			value, _ = l.fs.GetUint(spec.flag)
		case reflect.Uint64:
			value, _ = l.fs.GetUint64(spec.flag)
		case reflect.Float32, reflect.Float64:
			value, _ = l.fs.GetFloat64(spec.flag)
		}
		return convertValue[T](value)
	}

	raw := l.v.Get(key)
	var value any
	switch rt.Kind() {
	case reflect.String:
		value, _ = cast.ToStringE(raw)
	case reflect.Bool:
		value, _ = cast.ToBoolE(raw)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		value, _ = cast.ToIntE(raw)
	case reflect.Int64:
		if rt == durationType {
			value, _ = cast.ToDurationE(raw)
		} else {
			value, _ = cast.ToInt64E(raw)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		value, _ = cast.ToUintE(raw)
	case reflect.Uint64:
		value, _ = cast.ToUint64E(raw)
	case reflect.Float32, reflect.Float64:
		value, _ = cast.ToFloat64E(raw)
	}
	return convertValue[T](value)
}

// GetString returns the effective string value for key.
//
// Deprecated: use GetValue[string] instead.
func (l *Loader) GetString(key string) string { return l.v.GetString(key) }

// GetBool returns the effective boolean value for key.
//
// Deprecated: use GetValue[bool] instead.
func (l *Loader) GetBool(key string) bool { return l.v.GetBool(key) }

// GetInt returns the effective integer value for key.
//
// Deprecated: use GetValue[int] instead.
func (l *Loader) GetInt(key string) int { return l.v.GetInt(key) }

// GetInt64 returns the effective 64-bit integer value for key.
//
// Deprecated: use GetValue[int64] instead.
func (l *Loader) GetInt64(key string) int64 { return l.v.GetInt64(key) }

// GetUint returns the effective unsigned integer value for key.
//
// Deprecated: use GetValue[uint] instead.
func (l *Loader) GetUint(key string) uint { return l.v.GetUint(key) }

// GetUint64 returns the effective 64-bit unsigned integer value for key.
//
// Deprecated: use GetValue[uint64] instead.
func (l *Loader) GetUint64(key string) uint64 { return l.v.GetUint64(key) }

// GetFloat64 returns the effective floating-point value for key.
//
// Deprecated: use GetValue[float64] instead.
func (l *Loader) GetFloat64(key string) float64 { return l.v.GetFloat64(key) }

// GetDuration returns the effective duration value for key.
//
// Deprecated: use GetValue[time.Duration] instead.
func (l *Loader) GetDuration(key string) time.Duration { return l.v.GetDuration(key) }

// GetStringSlice returns the effective string slice value for key. Comma
// separated environment variables are split, matching the flag syntax.
func (l *Loader) GetStringSlice(key string) []string {
	if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
		values, _ := l.fs.GetStringSlice(spec.flag)
		return values
	}
	if env := os.Getenv(l.EnvName(key)); env != "" {
		return splitList(env)
	}
	return l.v.GetStringSlice(key)
}

// GetSlice returns the effective slice value for key. T is one of the types in
// SliceElement.
func (l *Loader) GetSlice[T SliceElement](key string) []T {
	rt := reflect.TypeFor[T]()
	if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
		var values any
		switch rt.Kind() {
		case reflect.String:
			values, _ = l.fs.GetStringSlice(spec.flag)
		case reflect.Bool:
			values, _ = l.fs.GetBoolSlice(spec.flag)
		case reflect.Int:
			values, _ = l.fs.GetIntSlice(spec.flag)
		case reflect.Int32:
			values, _ = l.fs.GetInt32Slice(spec.flag)
		case reflect.Int64:
			if rt == durationType {
				values, _ = l.fs.GetDurationSlice(spec.flag)
			} else {
				values, _ = l.fs.GetInt64Slice(spec.flag)
			}
		case reflect.Uint:
			values, _ = l.fs.GetUintSlice(spec.flag)
		case reflect.Float32:
			values, _ = l.fs.GetFloat32Slice(spec.flag)
		case reflect.Float64:
			values, _ = l.fs.GetFloat64Slice(spec.flag)
		}
		return convertSlice[T](values)
	}

	var raw any
	switch rt.Kind() {
	case reflect.String:
		raw, _ = cast.ToStringSliceE(l.v.Get(key))
	case reflect.Bool:
		raw, _ = cast.ToBoolSliceE(l.v.Get(key))
	case reflect.Int:
		raw, _ = cast.ToIntSliceE(l.v.Get(key))
	case reflect.Int32:
		raw, _ = cast.ToInt32SliceE(l.v.Get(key))
	case reflect.Int64:
		if rt == durationType {
			raw, _ = cast.ToDurationSliceE(l.v.Get(key))
		} else {
			raw, _ = cast.ToInt64SliceE(l.v.Get(key))
		}
	case reflect.Uint:
		raw, _ = cast.ToUintSliceE(l.v.Get(key))
	case reflect.Float32:
		raw, _ = cast.ToFloat32SliceE(l.v.Get(key))
	case reflect.Float64:
		raw, _ = cast.ToFloat64SliceE(l.v.Get(key))
	}

	return convertSlice[T](raw)
}

func convertValue[T any](value any) T {
	var zero T
	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return zero
	}
	return rv.Convert(reflect.TypeFor[T]()).Interface().(T)
}

func convertSlice[T any](values any) []T {
	rv := reflect.ValueOf(values)
	if !rv.IsValid() {
		return nil
	}
	rt := reflect.TypeFor[T]()
	out := make([]T, rv.Len())
	for i := range out {
		out[i] = rv.Index(i).Convert(rt).Interface().(T)
	}
	return out
}

func convertMap[T any](values any) map[string]T {
	rv := reflect.ValueOf(values)
	if !rv.IsValid() || rv.Kind() != reflect.Map {
		return nil
	}
	rt := reflect.TypeFor[T]()
	out := make(map[string]T, rv.Len())
	for _, key := range rv.MapKeys() {
		out[key.String()] = rv.MapIndex(key).Convert(rt).Interface().(T)
	}
	return out
}

// GetStringMap returns the effective string-keyed map value for key. T is one
// of the types in MapElement.
func (l *Loader) GetStringMap[T MapElement](key string) map[string]T {
	rt := reflect.TypeFor[T]()
	if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
		var values any
		switch rt.Kind() {
		case reflect.String:
			values, _ = l.fs.GetStringToString(spec.flag)
		case reflect.Int:
			values, _ = l.fs.GetStringToInt(spec.flag)
		case reflect.Int64:
			if rt != durationType {
				values, _ = l.fs.GetStringToInt64(spec.flag)
			}
		}
		if values != nil {
			return convertMap[T](values)
		}
	}

	rv := reflect.ValueOf(l.v.Get(key))
	if !rv.IsValid() || rv.Kind() != reflect.Map {
		return nil
	}

	out := make(map[string]T, rv.Len())
	for _, mapKey := range rv.MapKeys() {
		var value any
		switch rt.Kind() {
		case reflect.String:
			value, _ = cast.ToStringE(rv.MapIndex(mapKey).Interface())
		case reflect.Int:
			value, _ = cast.ToIntE(rv.MapIndex(mapKey).Interface())
		case reflect.Int64:
			if rt == durationType {
				value, _ = cast.ToDurationE(rv.MapIndex(mapKey).Interface())
			} else {
				value, _ = cast.ToInt64E(rv.MapIndex(mapKey).Interface())
			}
		}
		converted := reflect.ValueOf(value)
		if !converted.IsValid() {
			continue
		}
		out[mapKey.String()] = converted.Convert(rt).Interface().(T)
	}
	return out
}

// IsSet reports whether key has an effective value.
func (l *Loader) IsSet(key string) bool { return l.v.IsSet(key) }

// IsExplicit reports whether key was set by a changed flag, an environment
// variable, or the config file, rather than only receiving a default. It must
// be called after Load. Values set directly on the underlying viper instance
// are not tracked. IsExplicit is useful for computed defaults: register a
// placeholder default, load, and replace it when IsExplicit reports false.
func (l *Loader) IsExplicit(key string) bool {
	if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
		return true
	}
	if os.Getenv(l.EnvName(key)) != "" {
		return true
	}
	return l.v.InConfig(key)
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
