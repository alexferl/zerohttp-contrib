package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// errNotApplicable reports that a value form does not apply to a type, for
// example a comma-separated environment value for a slice of structs. Callers
// treat it as "no value" and fall through to the next source.
var errNotApplicable = errors.New("value form does not apply")

// convertTo converts raw to the type rt. Scalars are range-checked, slices and
// maps are converted element by element where the elements are scalar, and
// composite elements are returned for a later mapstructure decode.
func convertTo(rt reflect.Type, raw any) (any, error) {
	if raw == nil {
		return nil, nil
	}

	switch rt.Kind() {
	case reflect.Slice:
		return sliceItems(rt.Elem(), raw)
	case reflect.Map:
		if rt.Key().Kind() != reflect.String {
			return raw, nil
		}
		return mapItems(rt.Elem(), raw)
	case reflect.Array, reflect.Struct:
		if rt == timeType {
			return timeValue(raw)
		}
		return raw, nil
	default:
		value, err := convertScalarTo(rt, raw)
		if err != nil {
			return nil, err
		}
		return value.Interface(), nil
	}
}

// convertScalarTo converts raw to rt, which must be a scalar or duration type.
func convertScalarTo(rt reflect.Type, raw any) (reflect.Value, error) {
	out := reflect.New(rt).Elem()
	if rt == durationType {
		value, err := durationValue(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetInt(int64(value))
		return out, nil
	}

	switch rt.Kind() {
	case reflect.String:
		value, err := stringValue(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetString(value)
	case reflect.Bool:
		value, err := boolValue(raw)
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetBool(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value, err := intValue(raw, rt.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetInt(value)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value, err := uintValue(raw, rt.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetUint(value)
	case reflect.Float32, reflect.Float64:
		value, err := floatValue(raw, rt.Bits())
		if err != nil {
			return reflect.Value{}, err
		}
		out.SetFloat(value)
	default:
		return reflect.Value{}, fmt.Errorf("unsupported scalar type %s", rt)
	}
	return out, nil
}

func stringValue(raw any) (string, error) {
	switch value := raw.(type) {
	case string:
		return value, nil
	case []byte:
		return string(value), nil
	case json.Number:
		return value.String(), nil
	default:
		rv := reflect.ValueOf(raw)
		switch rv.Kind() {
		case reflect.String:
			return rv.String(), nil
		case reflect.Bool:
			return strconv.FormatBool(rv.Bool()), nil
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return strconv.FormatInt(rv.Int(), 10), nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return strconv.FormatUint(rv.Uint(), 10), nil
		case reflect.Float32, reflect.Float64:
			return strconv.FormatFloat(rv.Float(), 'g', -1, 64), nil
		}
		return "", fmt.Errorf("cannot convert %T to string", raw)
	}
}

func boolValue(raw any) (bool, error) {
	switch value := raw.(type) {
	case string:
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return false, err
		}
		return parsed, nil
	case json.Number:
		return numberBool(value)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() != 0, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() != 0, nil
	case reflect.Float32, reflect.Float64:
		return rv.Float() != 0, nil
	}
	return false, fmt.Errorf("cannot convert %T to bool", raw)
}

func numberBool(value json.Number) (bool, error) {
	parsed, err := strconv.ParseFloat(value.String(), 64)
	if err != nil {
		return false, err
	}
	return parsed != 0, nil
}

func intValue(raw any, bits int) (int64, error) {
	switch value := raw.(type) {
	case string:
		return strconv.ParseInt(value, 0, bits)
	case json.Number:
		return strconv.ParseInt(value.String(), 0, bits)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return checkIntBits(rv.Int(), bits)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value := rv.Uint()
		if value > math.MaxInt64 {
			return 0, fmt.Errorf("value %d overflows int64", value)
		}
		return checkIntBits(int64(value), bits)
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) {
			return 0, fmt.Errorf("value %v is not an integer", value)
		}
		if value < math.MinInt64 || value >= math.MaxInt64 {
			return 0, fmt.Errorf("value %v overflows int64", value)
		}
		return checkIntBits(int64(value), bits)
	}
	return 0, fmt.Errorf("cannot convert %T to integer", raw)
}

func checkIntBits(value int64, bits int) (int64, error) {
	if bits < 64 {
		min := -(int64(1) << (bits - 1))
		max := int64(1)<<(bits-1) - 1
		if value < min || value > max {
			return 0, fmt.Errorf("value %d overflows int%d", value, bits)
		}
	}
	return value, nil
}

func uintValue(raw any, bits int) (uint64, error) {
	switch value := raw.(type) {
	case string:
		return strconv.ParseUint(value, 0, bits)
	case json.Number:
		return strconv.ParseUint(value.String(), 0, bits)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value := rv.Int()
		if value < 0 {
			return 0, fmt.Errorf("value %d is negative", value)
		}
		return checkUintBits(uint64(value), bits)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return checkUintBits(rv.Uint(), bits)
	case reflect.Float32, reflect.Float64:
		value := rv.Float()
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) || value < 0 {
			return 0, fmt.Errorf("value %v is not an unsigned integer", value)
		}
		if value > math.MaxUint64 {
			return 0, fmt.Errorf("value %v overflows uint64", value)
		}
		return checkUintBits(uint64(value), bits)
	}
	return 0, fmt.Errorf("cannot convert %T to unsigned integer", raw)
}

func checkUintBits(value uint64, bits int) (uint64, error) {
	if bits < 64 {
		max := uint64(1)<<bits - 1
		if value > max {
			return 0, fmt.Errorf("value %d overflows uint%d", value, bits)
		}
	}
	return value, nil
}

func floatValue(raw any, bits int) (float64, error) {
	switch value := raw.(type) {
	case string:
		return strconv.ParseFloat(value, bits)
	case json.Number:
		return strconv.ParseFloat(value.String(), bits)
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(rv.Uint()), nil
	case reflect.Float32, reflect.Float64:
		return rv.Float(), nil
	}
	return 0, fmt.Errorf("cannot convert %T to float", raw)
}

func durationValue(raw any) (time.Duration, error) {
	switch value := raw.(type) {
	case string:
		return time.ParseDuration(value)
	case json.Number:
		parsed, err := strconv.ParseInt(value.String(), 0, 64)
		if err != nil {
			return 0, err
		}
		return time.Duration(parsed), nil
	}

	rv := reflect.ValueOf(raw)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return time.Duration(rv.Int()), nil
	case reflect.Float32, reflect.Float64:
		return time.Duration(rv.Float()), nil
	}
	return 0, fmt.Errorf("cannot convert %T to duration", raw)
}

func timeValue(raw any) (time.Time, error) {
	switch value := raw.(type) {
	case time.Time:
		return value, nil
	case string:
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return time.Time{}, err
		}
		return parsed, nil
	}
	return time.Time{}, fmt.Errorf("cannot convert %T to time", raw)
}

// sliceItems normalizes raw into a slice of element values. Comma-separated
// strings and JSON arrays are accepted for scalar elements; other composite
// elements are passed through for mapstructure.
func sliceItems(elem reflect.Type, raw any) ([]any, error) {
	if value, ok := raw.(string); ok {
		trimmed := strings.TrimSpace(value)
		if strings.HasPrefix(trimmed, "[") {
			var values []any
			if err := decodeJSON(trimmed, &values); err != nil {
				return nil, fmt.Errorf("parse JSON array: %w", err)
			}
			return values, nil
		}
		if !isConvertibleElement(elem) {
			return nil, errNotApplicable
		}
		parts := splitList(value)
		values := make([]any, len(parts))
		for i, part := range parts {
			converted, err := convertElement(elem, part)
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i, err)
			}
			values[i] = converted
		}
		return values, nil
	}

	rv := reflect.ValueOf(raw)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, fmt.Errorf("expected a list, got %T", raw)
	}
	values := make([]any, rv.Len())
	for i := range values {
		values[i] = rv.Index(i).Interface()
		if isConvertibleElement(elem) {
			converted, err := convertElement(elem, values[i])
			if err != nil {
				return nil, fmt.Errorf("element %d: %w", i, err)
			}
			values[i] = converted
		}
	}
	return values, nil
}

// mapItems normalizes raw into a string-keyed map of value elements.
func mapItems(elem reflect.Type, raw any) (map[string]any, error) {
	if value, ok := raw.(string); ok {
		trimmed := strings.TrimSpace(value)
		if strings.HasPrefix(trimmed, "{") {
			var values map[string]any
			if err := decodeJSON(trimmed, &values); err != nil {
				return nil, fmt.Errorf("parse JSON object: %w", err)
			}
			return convertMapValues(elem, values)
		}
		if !isConvertibleElement(elem) {
			return nil, errNotApplicable
		}
		values, err := parseMapPairs(value)
		if err != nil {
			return nil, err
		}
		return convertMapValues(elem, values)
	}

	rv := reflect.ValueOf(raw)
	if rv.Kind() != reflect.Map {
		return nil, fmt.Errorf("expected a map, got %T", raw)
	}
	values := make(map[string]any, rv.Len())
	for _, key := range rv.MapKeys() {
		name, err := mapKeyString(key)
		if err != nil {
			return nil, err
		}
		values[name] = rv.MapIndex(key).Interface()
	}
	return convertMapValues(elem, values)
}

func convertMapValues(elem reflect.Type, values map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
		if isConvertibleElement(elem) {
			converted, err := convertElement(elem, value)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}
			out[key] = converted
		}
	}
	return out, nil
}

func convertElement(elem reflect.Type, raw any) (any, error) {
	if elem == timeType {
		return timeValue(raw)
	}
	value, err := convertScalarTo(elem, raw)
	if err != nil {
		return nil, err
	}
	return value.Interface(), nil
}

func isConvertibleElement(typ reflect.Type) bool {
	if typ == timeType || typ == durationType {
		return true
	}
	switch typ.Kind() {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func mapKeyString(key reflect.Value) (string, error) {
	if key.Kind() == reflect.String {
		return key.String(), nil
	}
	if key.CanInterface() {
		return fmt.Sprint(key.Interface()), nil
	}
	return "", fmt.Errorf("unsupported map key type %s", key.Type())
}

func parseMapPairs(value string) (map[string]any, error) {
	out := make(map[string]any)
	for pair := range strings.SplitSeq(value, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		key, val, ok := strings.Cut(pair, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, fmt.Errorf("expected key=value pairs or a JSON object")
		}
		out[key] = strings.TrimSpace(val)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("expected key=value pairs or a JSON object")
	}
	return out, nil
}

func decodeJSON(value string, out any) error {
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	return decoder.Decode(out)
}
