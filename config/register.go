package config

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

var durationType = reflect.TypeFor[time.Duration]()

// Register creates flags and viper defaults for every scalar field in target.
//
// Flag names default to the mapstructure key with dots and underscores replaced
// by hyphens, so server.metrics_enabled becomes --server-metrics-enabled. Use
// `flag:"name"` to override the name, `flag:"-"` to skip the field, and
// `usage:"..."` for the flag description. Nested structs are traversed; slices
// and maps are left to the config file.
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

	return l.registerStruct(rt, rv, "")
}

func (l *Loader) registerStruct(rt reflect.Type, rv reflect.Value, prefix string) error {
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

		fv := rv.FieldByIndex(field.Index)
		ft := field.Type
		for ft.Kind() == reflect.Pointer {
			if fv.IsNil() {
				break
			}
			ft = ft.Elem()
			fv = fv.Elem()
		}

		switch {
		case ft.Kind() == reflect.Struct && ft != timeType:
			if err := l.registerStruct(ft, fv, key); err != nil {
				return err
			}
		default:
			if err := l.registerField(field, fv, key); err != nil {
				return err
			}
		}
	}

	return nil
}

func (l *Loader) registerField(field reflect.StructField, fv reflect.Value, key string) error {
	flag, usage, skip := fieldFlag(field, key)
	if skip {
		return nil
	}
	if _, ok := l.specs[key]; ok {
		return nil
	}
	if l.fs.Lookup(flag) != nil {
		return fmt.Errorf("flag --%s for config key %q is already registered", flag, key)
	}

	switch fv.Kind() {
	case reflect.String:
		l.String(flag, key, fv.String(), usage)
	case reflect.Bool:
		l.Bool(flag, key, fv.Bool(), usage)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32:
		l.Int(flag, key, int(fv.Int()), usage)
	case reflect.Int64:
		if fv.Type() == durationType {
			l.Duration(flag, key, time.Duration(fv.Int()), usage)
		} else {
			l.Int64(flag, key, fv.Int(), usage)
		}
	case reflect.Float32, reflect.Float64:
		l.Float64(flag, key, fv.Float(), usage)
	case reflect.Slice:
		if fv.Type().Elem().Kind() != reflect.String {
			return nil
		}
		values := make([]string, fv.Len())
		for i := range values {
			values[i] = fv.Index(i).String()
		}
		l.StringSlice(flag, key, values, usage)
	}

	return nil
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
