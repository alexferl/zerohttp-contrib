package config

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

var durationType = reflect.TypeFor[time.Duration]()

// Register creates flags and viper defaults for supported scalar and
// collection fields. Scalar kinds are string, bool, signed and unsigned
// integers, floats, and durations. Flag slices are []string, []bool, []int,
// []int32, []int64, []uint, []float32, []float64, and []time.Duration. Flag
// maps are map[string]string, map[string]int, and map[string]int64. Other
// slice and map types have no flags, but their non-nil defaults are registered
// and Unmarshal reads them from the environment where possible.
//
// Flag names default to the mapstructure key with dots and underscores replaced
// by hyphens, so server.metrics_enabled becomes --server-metrics-enabled. Use
// `flag:"name"` to override the name, `flag:"-"` to skip the flag, and
// `usage:"..."` for the flag description. A skipped supported field still
// contributes its default. On a nested struct, `flag:"-"` skips flags for the
// whole subtree. Nil pointers are traversed using zero values.
//
// Register is optional. Explicit String, Bool, and related registrations can be
// mixed with it, and an explicitly registered key wins.
func (l *Loader) Register(target any) error {
	rv := reflect.ValueOf(target)
	if !rv.IsValid() {
		return fmt.Errorf("config: nil register target")
	}

	rt := rv.Type()
	for rt.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return fmt.Errorf("config: nil register target")
		}
		rt = rt.Elem()
		rv = rv.Elem()
	}
	if rt.Kind() != reflect.Struct {
		return fmt.Errorf("config: register target must be a struct, got %s", rt.Kind())
	}

	return l.registerStruct(rt, rv, "", true)
}

func (l *Loader) registerStruct(rt reflect.Type, rv reflect.Value, prefix string, registerFlags bool) error {
	for field := range rt.Fields() {
		if !field.IsExported() {
			continue
		}

		name, squash, skip := mapstructureName(field)
		if skip {
			continue
		}

		key := prefix
		if !squash {
			key = name
			if prefix != "" {
				key = prefix + "." + name
			}
		}

		allowFlags := registerFlags
		if field.Tag.Get("flag") == "-" {
			allowFlags = false
		}

		ft, fv := derefTypeValue(field.Type, rv.FieldByIndex(field.Index))

		switch {
		case ft.Kind() == reflect.Struct && ft != timeType:
			if err := l.registerStruct(ft, fv, key, allowFlags); err != nil {
				return err
			}
		default:
			if err := l.registerField(field, fv, key, allowFlags); err != nil {
				return err
			}
		}
	}

	return nil
}

// derefTypeValue unwraps pointers in t. A nil pointer to a struct contributes a
// zero struct so its subtree still registers flags and defaults; nil pointers to
// other kinds remain skipped.
func derefTypeValue(t reflect.Type, v reflect.Value) (reflect.Type, reflect.Value) {
	elem := t
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}

	if elem.Kind() == reflect.Struct && elem != timeType {
		for t.Kind() == reflect.Pointer {
			if v.Kind() == reflect.Pointer && !v.IsNil() {
				v = v.Elem()
			} else {
				v = reflect.Zero(t.Elem())
			}
			t = t.Elem()
		}
		return t, v
	}

	for t.Kind() == reflect.Pointer {
		if v.IsNil() {
			break
		}
		t = t.Elem()
		v = v.Elem()
	}
	return t, v
}

func (l *Loader) registerField(field reflect.StructField, fv reflect.Value, key string, registerFlag bool) error {
	if key == "" {
		return nil
	}
	flag, usage, skip := fieldFlag(field, key)
	if _, ok := l.specs[key]; ok {
		return nil
	}
	if skip || !registerFlag {
		l.setDefault(key, fv)
		return nil
	}
	if l.fs.Lookup(flag) != nil {
		return fmt.Errorf("flag --%s for config key %q is already registered", flag, key)
	}

	switch fv.Kind() {
	case reflect.String:
		l.Value(flag, key, fv.String(), usage)
	case reflect.Bool:
		l.Value(flag, key, fv.Bool(), usage)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		l.Value(flag, key, int(fv.Int()), usage)
	case reflect.Int64:
		if fv.Type() == durationType {
			l.Value(flag, key, time.Duration(fv.Int()), usage)
		} else {
			l.Value(flag, key, fv.Int(), usage)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		l.Value(flag, key, uint(fv.Uint()), usage)
	case reflect.Uint64:
		l.Value(flag, key, fv.Uint(), usage)
	case reflect.Float32, reflect.Float64:
		l.Value(flag, key, fv.Float(), usage)
	case reflect.Slice:
		elem := fv.Type().Elem()
		switch elem.Kind() {
		case reflect.String:
			values := make([]string, fv.Len())
			for i := range values {
				values[i] = fv.Index(i).String()
			}
			l.Slice(flag, key, values, usage)
		case reflect.Bool:
			values := make([]bool, fv.Len())
			for i := range values {
				values[i] = fv.Index(i).Bool()
			}
			l.Slice(flag, key, values, usage)
		case reflect.Int:
			values := make([]int, fv.Len())
			for i := range values {
				values[i] = int(fv.Index(i).Int())
			}
			l.Slice(flag, key, values, usage)
		case reflect.Int32:
			values := make([]int32, fv.Len())
			for i := range values {
				values[i] = int32(fv.Index(i).Int())
			}
			l.Slice(flag, key, values, usage)
		case reflect.Int64:
			if elem == durationType {
				values := make([]time.Duration, fv.Len())
				for i := range values {
					values[i] = time.Duration(fv.Index(i).Int())
				}
				l.Slice(flag, key, values, usage)
			} else {
				values := make([]int64, fv.Len())
				for i := range values {
					values[i] = fv.Index(i).Int()
				}
				l.Slice(flag, key, values, usage)
			}
		case reflect.Uint:
			values := make([]uint, fv.Len())
			for i := range values {
				values[i] = uint(fv.Index(i).Uint())
			}
			l.Slice(flag, key, values, usage)
		case reflect.Float32:
			values := make([]float32, fv.Len())
			for i := range values {
				values[i] = float32(fv.Index(i).Float())
			}
			l.Slice(flag, key, values, usage)
		case reflect.Float64:
			values := make([]float64, fv.Len())
			for i := range values {
				values[i] = fv.Index(i).Float()
			}
			l.Slice(flag, key, values, usage)
		default:
			l.setDefault(key, fv)
		}
	case reflect.Map:
		if fv.Type().Key().Kind() != reflect.String {
			l.setDefault(key, fv)
			return nil
		}
		elem := fv.Type().Elem()
		switch elem.Kind() {
		case reflect.String:
			values := make(map[string]string, fv.Len())
			for _, name := range fv.MapKeys() {
				values[name.String()] = fv.MapIndex(name).String()
			}
			l.StringMap(flag, key, values, usage)
		case reflect.Int:
			values := make(map[string]int, fv.Len())
			for _, name := range fv.MapKeys() {
				values[name.String()] = int(fv.MapIndex(name).Int())
			}
			l.StringMap(flag, key, values, usage)
		case reflect.Int64:
			if elem == durationType {
				l.setDefault(key, fv)
				return nil
			}
			values := make(map[string]int64, fv.Len())
			for _, name := range fv.MapKeys() {
				values[name.String()] = fv.MapIndex(name).Int()
			}
			l.StringMap(flag, key, values, usage)
		default:
			l.setDefault(key, fv)
		}
	case reflect.Array:
		l.setDefault(key, fv)
	}

	return nil
}

// setDefault records a value for a field that has no flag, either through
// flag:"-" or a skipped parent struct.
func (l *Loader) setDefault(key string, fv reflect.Value) {
	switch fv.Kind() {
	case reflect.String:
		l.v.SetDefault(key, fv.String())
	case reflect.Bool:
		l.v.SetDefault(key, fv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		l.v.SetDefault(key, int(fv.Int()))
	case reflect.Int64:
		if fv.Type() == durationType {
			l.v.SetDefault(key, time.Duration(fv.Int()))
		} else {
			l.v.SetDefault(key, fv.Int())
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		l.v.SetDefault(key, uint(fv.Uint()))
	case reflect.Uint64:
		l.v.SetDefault(key, fv.Uint())
	case reflect.Float32, reflect.Float64:
		l.v.SetDefault(key, fv.Float())
	case reflect.Slice:
		if fv.Type().Elem().Kind() == reflect.String {
			values := make([]string, fv.Len())
			for i := range values {
				values[i] = fv.Index(i).String()
			}
			l.v.SetDefault(key, values)
			return
		}
		if fv.CanInterface() && !fv.IsNil() {
			l.v.SetDefault(key, fv.Interface())
		}
	case reflect.Map:
		if fv.CanInterface() && !fv.IsNil() {
			l.v.SetDefault(key, fv.Interface())
		}
	case reflect.Array:
		if fv.CanInterface() {
			l.v.SetDefault(key, fv.Interface())
		}
	}
}

func fieldFlag(field reflect.StructField, key string) (name, usage string, skip bool) {
	name = strings.NewReplacer(".", "-", "_", "-").Replace(key)
	usage = field.Tag.Get("usage")

	if tag, ok := field.Tag.Lookup("flag"); ok {
		switch tag {
		case "-":
			return "", "", true
		case "":
		default:
			name = tag
		}
	}

	return name, usage, false
}
