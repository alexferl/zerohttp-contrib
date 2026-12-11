package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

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

// WithConfigType sets the config file type. The default is "toml". "yml" is
// treated as "yaml".
func WithConfigType(typ string) Option {
	return func(l *Loader) { l.configType = typ }
}

// WithSearchPaths replaces the config file search paths. The defaults are ".",
// "/etc/<app>/", and "$HOME/.config/<app>". Environment variables in the paths
// are expanded.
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
	typ  reflect.Type
	def  any
}

type valueSource int

const (
	sourceNone valueSource = iota
	sourceDefault
	sourceFlag
	sourceEnv
	sourceFile
)

func (s valueSource) explicit() bool {
	return s == sourceFlag || s == sourceEnv || s == sourceFile
}

type resolvedValue struct {
	value  any
	source valueSource
}

// Loader reads configuration from a TOML file, environment variables, and
// flags, and exposes the effective values.
//
// Flags override environment variables, environment variables override the
// config file, and the config file overrides defaults. Environment variables
// are read once by Load; changing the environment afterwards does not affect
// the loader. A Loader is configured and loaded once at startup; it is not
// safe for concurrent use.
type Loader struct {
	appName     string
	envPrefix   string
	configName  string
	configType  string
	searchPaths []string
	args        []string
	fs          *pflag.FlagSet
	v           *viper.Viper

	specs    map[string]keySpec
	resolved map[string]resolvedValue
	env      map[string]string
	err      error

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
		resolved:    make(map[string]resolvedValue),
	}
	for _, opt := range opts {
		opt(l)
	}
	l.configType = normalizeConfigType(l.configType)

	if l.fs == nil {
		l.fs = pflag.NewFlagSet(appName, pflag.ContinueOnError)
	}
	if l.fs.Lookup("config") == nil {
		l.fs.String("config", "", "path to config file")
	}

	l.v = viper.New()
	l.v.SetConfigType(l.configType)

	return l
}

// AppName returns the application name.
func (l *Loader) AppName() string { return l.appName }

// EnvPrefix returns the environment variable prefix.
func (l *Loader) EnvPrefix() string { return l.envPrefix }

// EnvName returns the environment variable name for a config key.
func (l *Loader) EnvName(key string) string {
	key = strings.ReplaceAll(strings.ToLower(key), ".", "_")
	return l.envPrefix + "_" + strings.ToUpper(key)
}

// FlagSet returns the loader's flag set.
func (l *Loader) FlagSet() *pflag.FlagSet { return l.fs }

// Args returns the positional arguments left after flag parsing. It is
// populated by Load.
func (l *Loader) Args() []string { return l.fs.Args() }

// Viper returns the underlying viper instance. Values on the instance are not
// synchronized with the loader's resolved configuration.
func (l *Loader) Viper() *viper.Viper { return l.v }

// ConfigPath returns the path of the config file that was read, or an empty
// string when no file was found. It is populated by Load.
func (l *Loader) ConfigPath() string { return l.configPath }

// Value registers a scalar flag and its config key. T is one of the types in
// Scalar. time.Duration uses duration syntax such as 1s.
func (l *Loader) Value[T Scalar](flag, key string, def T, usage string) {
	l.registerScalar(flag, key, def, usage, reflect.TypeFor[T]())
}

func (l *Loader) registerScalar(flag, key string, def any, usage string, typ reflect.Type) {
	if l.fs.Lookup(flag) != nil {
		l.addErr(fmt.Errorf("flag --%s is already registered", flag))
		return
	}

	rv := reflect.ValueOf(def)
	switch typ.Kind() {
	case reflect.String:
		l.fs.String(flag, rv.String(), usage)
	case reflect.Bool:
		l.fs.Bool(flag, rv.Bool(), usage)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		l.fs.Int(flag, int(rv.Int()), usage)
	case reflect.Int64:
		if typ == durationType {
			l.fs.Duration(flag, time.Duration(rv.Int()), usage)
		} else {
			l.fs.Int64(flag, rv.Int(), usage)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		l.fs.Uint(flag, uint(rv.Uint()), usage)
	case reflect.Uint64:
		l.fs.Uint64(flag, rv.Uint(), usage)
	case reflect.Float32, reflect.Float64:
		l.fs.Float64(flag, rv.Float(), usage)
	default:
		l.addErr(fmt.Errorf("config key %q has unsupported type %s", key, typ))
		return
	}

	l.bind(flag, key, typ, def)
}

// TODO(v2): remove the typed scalar methods and getters covered by Value and
// GetValue.

// String registers a string flag and its config key.
//
// Deprecated: use Value[string] instead.
func (l *Loader) String(flag, key, def, usage string) { l.Value(flag, key, def, usage) }

// Bool registers a boolean flag and its config key.
//
// Deprecated: use Value[bool] instead.
func (l *Loader) Bool(flag, key string, def bool, usage string) { l.Value(flag, key, def, usage) }

// Int registers an integer flag and its config key.
//
// Deprecated: use Value[int] instead.
func (l *Loader) Int(flag, key string, def int, usage string) { l.Value(flag, key, def, usage) }

// Int64 registers a 64-bit integer flag and its config key.
//
// Deprecated: use Value[int64] instead.
func (l *Loader) Int64(flag, key string, def int64, usage string) { l.Value(flag, key, def, usage) }

// Uint registers an unsigned integer flag and its config key.
//
// Deprecated: use Value[uint] instead.
func (l *Loader) Uint(flag, key string, def uint, usage string) { l.Value(flag, key, def, usage) }

// Uint64 registers a 64-bit unsigned integer flag and its config key.
//
// Deprecated: use Value[uint64] instead.
func (l *Loader) Uint64(flag, key string, def uint64, usage string) {
	l.Value(flag, key, def, usage)
}

// Float64 registers a floating-point flag and its config key.
//
// Deprecated: use Value[float64] instead.
func (l *Loader) Float64(flag, key string, def float64, usage string) {
	l.Value(flag, key, def, usage)
}

// Duration registers a duration flag and its config key.
//
// Deprecated: use Value[time.Duration] instead.
func (l *Loader) Duration(flag, key string, def time.Duration, usage string) {
	l.Value(flag, key, def, usage)
}

// StringSlice registers a comma-separated string slice flag and its config
// key.
func (l *Loader) StringSlice(flag, key string, def []string, usage string) {
	l.Slice(flag, key, def, usage)
}

// Slice registers a comma-separated slice flag and its config key. T is one of
// the types in SliceElement. []time.Duration uses duration syntax such as 1s.
func (l *Loader) Slice[T SliceElement](flag, key string, def []T, usage string) {
	l.registerSlice(flag, key, def, usage, reflect.SliceOf(reflect.TypeFor[T]()))
}

func (l *Loader) registerSlice(flag, key string, def any, usage string, typ reflect.Type) {
	if l.fs.Lookup(flag) != nil {
		l.addErr(fmt.Errorf("flag --%s is already registered", flag))
		return
	}

	rv := reflect.ValueOf(def)
	elem := typ.Elem()
	switch elem.Kind() {
	case reflect.String:
		values := make([]string, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).String()
		}
		l.fs.StringSlice(flag, values, usage)
	case reflect.Bool:
		values := make([]bool, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).Bool()
		}
		l.fs.BoolSlice(flag, values, usage)
	case reflect.Int:
		values := make([]int, rv.Len())
		for i := range values {
			values[i] = int(rv.Index(i).Int())
		}
		l.fs.IntSlice(flag, values, usage)
	case reflect.Int32:
		values := make([]int32, rv.Len())
		for i := range values {
			values[i] = int32(rv.Index(i).Int())
		}
		l.fs.Int32Slice(flag, values, usage)
	case reflect.Int64:
		if elem == durationType {
			values := make([]time.Duration, rv.Len())
			for i := range values {
				values[i] = time.Duration(rv.Index(i).Int())
			}
			l.fs.DurationSlice(flag, values, usage)
		} else {
			values := make([]int64, rv.Len())
			for i := range values {
				values[i] = rv.Index(i).Int()
			}
			l.fs.Int64Slice(flag, values, usage)
		}
	case reflect.Uint:
		values := make([]uint, rv.Len())
		for i := range values {
			values[i] = uint(rv.Index(i).Uint())
		}
		l.fs.UintSlice(flag, values, usage)
	case reflect.Float32:
		values := make([]float32, rv.Len())
		for i := range values {
			values[i] = float32(rv.Index(i).Float())
		}
		l.fs.Float32Slice(flag, values, usage)
	case reflect.Float64:
		values := make([]float64, rv.Len())
		for i := range values {
			values[i] = rv.Index(i).Float()
		}
		l.fs.Float64Slice(flag, values, usage)
	default:
		l.addErr(fmt.Errorf("config key %q has unsupported slice element type %s", key, elem))
		return
	}

	l.bind(flag, key, typ, def)
}

// StringMap registers a string-keyed map flag and its config key. T is one of
// the types in MapElement. time.Duration values have no flag and are left to
// the config file, environment, or default.
func (l *Loader) StringMap[T MapElement](flag, key string, def map[string]T, usage string) {
	l.registerMap(flag, key, def, usage, reflect.MapOf(reflect.TypeFor[string](), reflect.TypeFor[T]()))
}

func (l *Loader) registerMap(flag, key string, def any, usage string, typ reflect.Type) {
	elem := typ.Elem()
	if elem == durationType {
		if def != nil {
			l.v.SetDefault(normalizeKey(key), def)
		}
		return
	}
	if l.fs.Lookup(flag) != nil {
		l.addErr(fmt.Errorf("flag --%s is already registered", flag))
		return
	}

	rv := reflect.ValueOf(def)
	switch elem.Kind() {
	case reflect.String:
		values := make(map[string]string, rv.Len())
		for _, k := range rv.MapKeys() {
			values[k.String()] = rv.MapIndex(k).String()
		}
		l.fs.StringToString(flag, values, usage)
	case reflect.Int:
		values := make(map[string]int, rv.Len())
		for _, k := range rv.MapKeys() {
			values[k.String()] = int(rv.MapIndex(k).Int())
		}
		l.fs.StringToInt(flag, values, usage)
	case reflect.Int64:
		values := make(map[string]int64, rv.Len())
		for _, k := range rv.MapKeys() {
			values[k.String()] = rv.MapIndex(k).Int()
		}
		l.fs.StringToInt64(flag, values, usage)
	default:
		l.addErr(fmt.Errorf("config key %q has unsupported map value type %s", key, elem))
		return
	}

	l.bind(flag, key, typ, def)
}

func (l *Loader) bind(flag, key string, typ reflect.Type, def any) {
	key = normalizeKey(key)
	if existing, ok := l.specs[key]; ok && existing.flag != flag {
		l.addErr(fmt.Errorf("config key %q is already registered by flag %q", key, existing.flag))
		return
	}

	f := l.fs.Lookup(flag)
	if f == nil {
		l.addErr(fmt.Errorf("flag %q is not registered", flag))
		return
	}

	l.specs[key] = keySpec{flag: flag, typ: typ, def: def}
	l.v.SetDefault(key, def)
	if err := l.v.BindPFlag(key, f); err != nil {
		l.addErr(fmt.Errorf("bind %s to --%s: %w", key, flag, err))
	}
}

func (l *Loader) addErr(err error) {
	l.err = errors.Join(l.err, err)
}

// Load parses the flags, reads the config file, and resolves every registered
// value. Resolution errors, including values that overflow their type, are
// returned. Values remain available through the Get methods.
//
// The config file is selected by --config, then <PREFIX>_CONFIG, then a file
// named after WithConfigName with the configured type's extension in the
// configured search paths. For YAML both .yaml and .yml are searched, in that
// order, and both are accepted for an explicit file. A missing searched file is
// ignored.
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

	l.env = snapshotEnv()

	if path == "" {
		path = l.findConfigFile()
	}
	if path != "" {
		if err := l.readConfig(path); err != nil {
			return err
		}
	}

	l.configPath = l.v.ConfigFileUsed()

	if err := l.validateEnvNames(); err != nil {
		return err
	}

	for key, spec := range l.specs {
		value, err := l.resolveSpec(key, spec)
		if err != nil {
			return err
		}
		l.resolved[key] = value
	}

	return nil
}

func (l *Loader) readConfig(path string) error {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	if !slices.Contains(l.configExtensions(), ext) {
		return fmt.Errorf("config file %q must have a %s extension", path, l.extensionDescription())
	}

	l.v.SetConfigFile(path)
	if err := l.v.ReadInConfig(); err != nil {
		return fmt.Errorf("read config file %q: %w", path, err)
	}
	return nil
}

func (l *Loader) findConfigFile() string {
	for _, dir := range l.searchPaths {
		dir = os.ExpandEnv(dir)
		for _, ext := range l.configExtensions() {
			path := filepath.Join(dir, l.configName+"."+ext)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path
			}
		}
	}
	return ""
}

func (l *Loader) configExtensions() []string {
	switch l.configType {
	case "yaml":
		return []string{"yaml", "yml"}
	default:
		return []string{l.configType}
	}
}

func (l *Loader) extensionDescription() string {
	exts := l.configExtensions()
	parts := make([]string, len(exts))
	for i, ext := range exts {
		parts[i] = "." + ext
	}
	return strings.Join(parts, " or ")
}

func (l *Loader) validateEnvNames() error {
	keys := slices.Sorted(maps.Keys(l.specs))
	seen := make(map[string]string, len(keys))
	for _, key := range keys {
		env := l.EnvName(key)
		if other, ok := seen[env]; ok {
			return fmt.Errorf("config keys %q and %q share environment variable %s", other, key, env)
		}
		seen[env] = key
	}
	return nil
}

func (l *Loader) resolveSpec(key string, spec keySpec) (resolvedValue, error) {
	if spec.flag != "" && l.fs.Changed(spec.flag) {
		raw, err := l.flagValue(spec)
		if err != nil {
			return resolvedValue{}, fmt.Errorf("%s: %w", key, err)
		}
		value, err := convertTo(spec.typ, raw)
		if err != nil {
			return resolvedValue{}, l.valueError(key, sourceFlag, err)
		}
		return resolvedValue{value: value, source: sourceFlag}, nil
	}

	if env, ok := l.getenv(l.EnvName(key)); ok {
		value, err := convertTo(spec.typ, env)
		if err != nil {
			if errors.Is(err, errNotApplicable) {
				// The environment form does not apply to this type. Fall
				// through to the config file or default.
			} else {
				return resolvedValue{}, l.valueError(key, sourceEnv, err)
			}
		} else {
			return resolvedValue{value: value, source: sourceEnv}, nil
		}
	}

	if l.v.InConfig(key) {
		value, err := convertTo(spec.typ, l.v.Get(key))
		if err != nil {
			return resolvedValue{}, l.valueError(key, sourceFile, err)
		}
		return resolvedValue{value: value, source: sourceFile}, nil
	}

	if spec.def == nil {
		return resolvedValue{source: sourceNone}, nil
	}
	value, err := convertTo(spec.typ, spec.def)
	if err != nil {
		return resolvedValue{}, l.valueError(key, sourceDefault, err)
	}
	return resolvedValue{value: value, source: sourceDefault}, nil
}

func (l *Loader) flagValue(spec keySpec) (any, error) {
	typ := spec.typ
	switch typ.Kind() {
	case reflect.Slice:
		elem := typ.Elem()
		if elem == durationType {
			return l.fs.GetDurationSlice(spec.flag)
		}
		switch elem.Kind() {
		case reflect.String:
			return l.fs.GetStringSlice(spec.flag)
		case reflect.Bool:
			return l.fs.GetBoolSlice(spec.flag)
		case reflect.Int:
			return l.fs.GetIntSlice(spec.flag)
		case reflect.Int32:
			return l.fs.GetInt32Slice(spec.flag)
		case reflect.Int64:
			return l.fs.GetInt64Slice(spec.flag)
		case reflect.Uint:
			return l.fs.GetUintSlice(spec.flag)
		case reflect.Float32:
			return l.fs.GetFloat32Slice(spec.flag)
		case reflect.Float64:
			return l.fs.GetFloat64Slice(spec.flag)
		}
	case reflect.Map:
		switch typ.Elem().Kind() {
		case reflect.String:
			return l.fs.GetStringToString(spec.flag)
		case reflect.Int:
			return l.fs.GetStringToInt(spec.flag)
		case reflect.Int64:
			return l.fs.GetStringToInt64(spec.flag)
		}
	default:
		if typ == durationType {
			return l.fs.GetDuration(spec.flag)
		}
		switch typ.Kind() {
		case reflect.String:
			return l.fs.GetString(spec.flag)
		case reflect.Bool:
			return l.fs.GetBool(spec.flag)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
			return l.fs.GetInt(spec.flag)
		case reflect.Int64:
			return l.fs.GetInt64(spec.flag)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
			return l.fs.GetUint(spec.flag)
		case reflect.Uint64:
			return l.fs.GetUint64(spec.flag)
		case reflect.Float32, reflect.Float64:
			return l.fs.GetFloat64(spec.flag)
		}
	}
	return nil, fmt.Errorf("unsupported type %s", typ)
}

func (l *Loader) valueError(key string, source valueSource, err error) error {
	if errors.Is(err, errNotApplicable) {
		return err
	}
	if source == sourceEnv {
		return fmt.Errorf("%s (%s): %w", key, l.EnvName(key), err)
	}
	return fmt.Errorf("%s: %w", key, err)
}

// TODO(v2): rename Get to Raw and reserve Get for generic typed access.

// Get returns the effective value for key. Environment values are returned as
// their raw strings; typed getters decode them.
func (l *Loader) Get(key string) any {
	value, _ := l.lookup(key)
	return value
}

// GetValue returns the effective scalar value for key. T is one of the types in
// Scalar. An error is returned when the effective value cannot be converted to
// T without truncation.
func (l *Loader) GetValue[T Scalar](key string) (T, error) {
	var zero T
	raw, source := l.lookup(key)
	if raw == nil {
		return zero, nil
	}
	value, err := convertScalarTo(reflect.TypeFor[T](), raw)
	if err != nil {
		return zero, l.valueError(key, source, err)
	}
	return value.Interface().(T), nil
}

// GetString returns the effective string value for key.
//
// Deprecated: use GetValue[string] instead.
func (l *Loader) GetString(key string) string {
	value, _ := l.GetValue[string](key)
	return value
}

// GetBool returns the effective boolean value for key.
//
// Deprecated: use GetValue[bool] instead.
func (l *Loader) GetBool(key string) bool {
	value, _ := l.GetValue[bool](key)
	return value
}

// GetInt returns the effective integer value for key.
//
// Deprecated: use GetValue[int] instead.
func (l *Loader) GetInt(key string) int {
	value, _ := l.GetValue[int](key)
	return value
}

// GetInt64 returns the effective 64-bit integer value for key.
//
// Deprecated: use GetValue[int64] instead.
func (l *Loader) GetInt64(key string) int64 {
	value, _ := l.GetValue[int64](key)
	return value
}

// GetUint returns the effective unsigned integer value for key.
//
// Deprecated: use GetValue[uint] instead.
func (l *Loader) GetUint(key string) uint {
	value, _ := l.GetValue[uint](key)
	return value
}

// GetUint64 returns the effective 64-bit unsigned integer value for key.
//
// Deprecated: use GetValue[uint64] instead.
func (l *Loader) GetUint64(key string) uint64 {
	value, _ := l.GetValue[uint64](key)
	return value
}

// GetFloat64 returns the effective floating-point value for key.
//
// Deprecated: use GetValue[float64] instead.
func (l *Loader) GetFloat64(key string) float64 {
	value, _ := l.GetValue[float64](key)
	return value
}

// GetDuration returns the effective duration value for key.
//
// Deprecated: use GetValue[time.Duration] instead.
func (l *Loader) GetDuration(key string) time.Duration {
	value, _ := l.GetValue[time.Duration](key)
	return value
}

// GetStringSlice returns the effective string slice value for key. Comma
// separated environment variables are split, matching the flag syntax, and
// JSON arrays are accepted.
func (l *Loader) GetStringSlice(key string) ([]string, error) {
	return l.GetSlice[string](key)
}

// GetSlice returns the effective slice value for key. T is one of the types in
// SliceElement.
func (l *Loader) GetSlice[T SliceElement](key string) ([]T, error) {
	raw, source := l.lookup(key)
	if raw == nil {
		return nil, nil
	}
	items, err := sliceItems(reflect.TypeFor[T](), raw)
	if err != nil {
		return nil, l.valueError(key, source, err)
	}
	out := make([]T, len(items))
	for i, item := range items {
		value, err := convertScalarTo(reflect.TypeFor[T](), item)
		if err != nil {
			return nil, l.valueError(key, source, fmt.Errorf("element %d: %w", i, err))
		}
		out[i] = value.Interface().(T)
	}
	return out, nil
}

// GetStringMap returns the effective string-keyed map value for key. T is one
// of the types in MapElement.
func (l *Loader) GetStringMap[T MapElement](key string) (map[string]T, error) {
	raw, source := l.lookup(key)
	if raw == nil {
		return nil, nil
	}
	values, err := mapItems(reflect.TypeFor[T](), raw)
	if err != nil {
		return nil, l.valueError(key, source, err)
	}
	out := make(map[string]T, len(values))
	for name, item := range values {
		value, err := convertScalarTo(reflect.TypeFor[T](), item)
		if err != nil {
			return nil, l.valueError(key, source, fmt.Errorf("key %q: %w", name, err))
		}
		out[name] = value.Interface().(T)
	}
	return out, nil
}

// IsSet reports whether key has an effective value.
func (l *Loader) IsSet(key string) bool {
	value, _ := l.lookup(key)
	return value != nil
}

// IsExplicit reports whether key was set by a changed flag, an environment
// variable, or the config file, rather than only receiving a default. It must
// be called after Load. Values set directly on the underlying viper instance
// are not tracked. IsExplicit is useful for computed defaults: register a
// placeholder default, load, and replace it when IsExplicit reports false.
func (l *Loader) IsExplicit(key string) bool {
	_, source := l.lookup(key)
	return source.explicit()
}

func (l *Loader) lookup(key string) (any, valueSource) {
	key = normalizeKey(key)
	if spec, ok := l.specs[key]; ok {
		if value, ok := l.resolved[key]; ok {
			return value.value, value.source
		}
		if spec.def == nil {
			return nil, sourceNone
		}
		return spec.def, sourceDefault
	}

	if env, ok := l.getenv(l.EnvName(key)); ok {
		return env, sourceEnv
	}
	if l.v.InConfig(key) {
		return l.v.Get(key), sourceFile
	}
	value := l.v.Get(key)
	if value == nil {
		return nil, sourceNone
	}
	return value, sourceDefault
}

func (l *Loader) getenv(name string) (string, bool) {
	if l.env != nil {
		value, ok := l.env[name]
		return value, ok && value != ""
	}
	value := os.Getenv(name)
	return value, value != ""
}

func normalizeKey(key string) string {
	return strings.ToLower(key)
}

func normalizeConfigType(typ string) string {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "", "toml":
		return "toml"
	case "yaml", "yml":
		return "yaml"
	default:
		return strings.ToLower(strings.TrimSpace(typ))
	}
}

func snapshotEnv() map[string]string {
	env := make(map[string]string)
	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			env[name] = value
		}
	}
	return env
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
