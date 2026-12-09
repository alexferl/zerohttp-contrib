package config

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"
)

var timeType = reflect.TypeFor[time.Time]()

// Unmarshal decodes the effective configuration into target. It must be called
// after Load.
//
// Unlike plain viper.Unmarshal, Unmarshal also binds environment variables for
// scalar fields and string slices in target, so fields without a flag and
// without a default still pick up <PREFIX>_... values. String slices use
// comma-separated environment values, matching the StringSlice flag syntax.
// Struct fields are traversed recursively using mapstructure tags. Other
// slices, maps, and arrays read from the config file or viper defaults.
func (l *Loader) Unmarshal(target any) error {
	if target == nil {
		return fmt.Errorf("config: nil unmarshal target")
	}

	if err := l.bindStructEnv(reflect.TypeOf(target), ""); err != nil {
		return err
	}
	if err := l.v.Unmarshal(target); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	return nil
}

func (l *Loader) bindStructEnv(t reflect.Type, prefix string) error {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || t == timeType {
		return nil
	}

	for field := range t.Fields() {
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

		ft := field.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}

		switch {
		case ft.Kind() == reflect.Struct && ft != timeType:
			if err := l.bindStructEnv(ft, key); err != nil {
				return err
			}
		case isScalar(ft):
			if key == "" {
				continue
			}
			env := l.EnvName(key)
			if err := l.v.BindEnv(key, env); err != nil {
				return fmt.Errorf("bind %s to %s: %w", key, env, err)
			}
		case ft.Kind() == reflect.Slice && ft.Elem().Kind() == reflect.String:
			if key == "" {
				continue
			}
			env := os.Getenv(l.EnvName(key))
			if env == "" {
				continue
			}
			// A changed flag wins over the environment, matching the loader's
			// documented precedence.
			if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
				continue
			}
			l.v.Set(key, splitList(env))
		}
	}

	return nil
}

func mapstructureName(field reflect.StructField) (name string, squash, skip bool) {
	tag, ok := field.Tag.Lookup("mapstructure")
	if !ok {
		if field.Anonymous {
			return "", true, false
		}
		return field.Name, false, false
	}

	parts := strings.Split(tag, ",")
	name = parts[0]
	if name == "-" {
		return "", false, true
	}
	for _, opt := range parts[1:] {
		if opt == "squash" {
			squash = true
		}
	}
	if name == "" && !squash {
		name = field.Name
	}
	return name, squash, false
}

func isScalar(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool,
		reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}
