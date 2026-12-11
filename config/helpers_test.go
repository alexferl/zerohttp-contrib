package config

import "testing"

func mustGetValue[T Scalar](t *testing.T, l *Loader, key string) T {
	t.Helper()
	value, err := l.GetValue[T](key)
	if err != nil {
		t.Fatalf("GetValue[%T](%q): %v", value, key, err)
	}
	return value
}

func mustGetSlice[T SliceElement](t *testing.T, l *Loader, key string) []T {
	t.Helper()
	values, err := l.GetSlice[T](key)
	if err != nil {
		t.Fatalf("GetSlice[%T](%q): %v", values, key, err)
	}
	return values
}

func mustGetStringMap[T MapElement](t *testing.T, l *Loader, key string) map[string]T {
	t.Helper()
	values, err := l.GetStringMap[T](key)
	if err != nil {
		t.Fatalf("GetStringMap[%T](%q): %v", values, key, err)
	}
	return values
}

func mustGetStringSlice(t *testing.T, l *Loader, key string) []string {
	t.Helper()
	values, err := l.GetStringSlice(key)
	if err != nil {
		t.Fatalf("GetStringSlice(%q): %v", key, err)
	}
	return values
}
