package config

import (
	"encoding/json"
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
// scalar fields, slices of scalar elements, and maps with string keys and
// scalar values. Slices use comma-separated environment values, matching the
// StringSlice flag syntax, and JSON arrays. Maps use comma-separated key=value
// pairs and JSON objects. JSON also covers slices and maps with composite
// values. Struct fields are traversed recursively using mapstructure tags.
// Arrays and other composite fields read from the config file or viper
// defaults.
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
		case ft.Kind() == reflect.Slice:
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
			values, ok, err := parseSliceEnv(env, isScalar(ft.Elem()))
			if err != nil {
				return fmt.Errorf("parse %s: %w", l.EnvName(key), err)
			}
			if ok {
				l.v.Set(key, values)
			}
		case ft.Kind() == reflect.Map && ft.Key().Kind() == reflect.String:
			if key == "" {
				continue
			}
			env := os.Getenv(l.EnvName(key))
			if env == "" {
				continue
			}
			if spec, ok := l.specs[key]; ok && l.fs.Changed(spec.flag) {
				continue
			}
			values, ok, err := parseMapEnv(env, isScalar(ft.Elem()))
			if err != nil {
				return fmt.Errorf("parse %s: %w", l.EnvName(key), err)
			}
			if ok {
				l.v.Set(key, values)
			}
		}
	}

	return nil
}

func parseSliceEnv(value string, scalarElem bool) (any, bool, error) {
	if strings.HasPrefix(strings.TrimSpace(value), "[") {
		var values []any
		if err := json.Unmarshal([]byte(value), &values); err != nil {
			return nil, false, fmt.Errorf("parse JSON array: %w", err)
		}
		return values, true, nil
	}
	if !scalarElem {
		return nil, false, nil
	}
	return splitList(value), true, nil
}

func parseMapEnv(value string, scalarVal bool) (any, bool, error) {
	if strings.HasPrefix(strings.TrimSpace(value), "{") {
		var values map[string]any
		if err := json.Unmarshal([]byte(value), &values); err != nil {
			return nil, false, fmt.Errorf("parse JSON object: %w", err)
		}
		return values, true, nil
	}
	if !scalarVal {
		return nil, false, nil
	}

	out := make(map[string]string)
	for pair := range strings.SplitSeq(value, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		key, val, ok := strings.Cut(pair, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, false, fmt.Errorf("expected key=value pairs or a JSON object, got %q", pair)
		}
		out[key] = strings.TrimSpace(val)
	}
	if len(out) == 0 {
		return nil, false, fmt.Errorf("expected key=value pairs or a JSON object, got %q", value)
	}
	return out, true, nil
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
