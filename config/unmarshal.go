package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
)

var timeType = reflect.TypeFor[time.Time]()

// Unmarshal decodes the effective configuration into target. It must be called
// after Load.
//
// Only values with an effective source are decoded. Fields that have no flag,
// environment variable, config file entry, or registered default keep the value
// they had in target. Scalar fields, slices of scalar elements, and maps with
// string keys and scalar values also read environment variables that were not
// registered. Slices use comma-separated environment values, matching the
// StringSlice flag syntax, and JSON arrays. Maps use comma-separated key=value
// pairs and JSON objects. JSON also covers slices and maps with composite
// values. Struct fields are traversed recursively using mapstructure tags.
// Recursive struct types are rejected with an error.
func (l *Loader) Unmarshal(target any) error {
	if target == nil {
		return fmt.Errorf("config: nil unmarshal target")
	}
	rv := reflect.ValueOf(target)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("config: nil unmarshal target")
	}

	settings := make(map[string]any)
	if err := l.collect(rv.Type().Elem(), rv.Elem(), settings, "", make(map[reflect.Type]bool)); err != nil {
		return err
	}

	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:           target,
		WeaklyTypedInput: true,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.StringToTimeHookFunc(time.RFC3339),
			stringToWeakSliceHookFunc(","),
		),
	})
	if err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	if err := decoder.Decode(settings); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	return nil
}

// collect builds the effective settings map for the target struct.
func (l *Loader) collect(rt reflect.Type, target reflect.Value, dst map[string]any, prefix string, path map[reflect.Type]bool) error {
	for rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	if rt.Kind() != reflect.Struct || rt == timeType {
		return nil
	}
	if path[rt] {
		return fmt.Errorf("config: recursive type %s is not supported", rt)
	}
	path[rt] = true
	defer delete(path, rt)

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

		ft := field.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}

		switch {
		case ft.Kind() == reflect.Struct && ft != timeType:
			targetField := fieldValue(target, field.Index)
			if squash {
				if err := l.collect(ft, derefValue(targetField, ft), dst, key, path); err != nil {
					return err
				}
			} else {
				child := make(map[string]any)
				if err := l.collect(ft, derefValue(targetField, ft), child, key, path); err != nil {
					return err
				}
				if len(child) > 0 {
					dst[name] = child
				}
			}
		default:
			if key == "" {
				continue
			}
			raw, source := l.lookup(key)
			if raw == nil {
				continue
			}
			if !source.explicit() && hasValue(fieldValue(target, field.Index)) {
				continue
			}
			value, err := convertTo(ft, raw)
			if err != nil {
				if errors.Is(err, errNotApplicable) {
					continue
				}
				return l.valueError(key, source, err)
			}
			dst[name] = value
		}
	}

	return nil
}

func fieldValue(target reflect.Value, index []int) reflect.Value {
	if !target.IsValid() {
		return reflect.Value{}
	}
	value := target
	for _, i := range index {
		for value.Kind() == reflect.Pointer {
			if value.IsNil() {
				return reflect.Value{}
			}
			value = value.Elem()
		}
		if value.Kind() != reflect.Struct {
			return reflect.Value{}
		}
		value = value.Field(i)
	}
	return value
}

func derefValue(value reflect.Value, elem reflect.Type) reflect.Value {
	if !value.IsValid() {
		return reflect.Zero(elem)
	}
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Zero(elem)
		}
		value = value.Elem()
	}
	return value
}

func hasValue(value reflect.Value) bool {
	if !value.IsValid() {
		return false
	}
	for value.Kind() == reflect.Pointer || value.Kind() == reflect.Interface {
		if value.IsNil() {
			return false
		}
		value = value.Elem()
	}
	return !value.IsZero()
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

func stringToWeakSliceHookFunc(sep string) mapstructure.DecodeHookFunc {
	return func(from reflect.Type, to reflect.Type, data any) (any, error) {
		if from.Kind() != reflect.String || to.Kind() != reflect.Slice {
			return data, nil
		}
		raw := data.(string)
		if raw == "" {
			return []string{}, nil
		}
		return strings.Split(raw, sep), nil
	}
}
