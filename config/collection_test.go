package config

import (
	"testing"
	"time"
)

type (
	namedInt    int
	namedString string
)

func TestSliceFlagsAndGet(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs(
		"--strings", "a,b",
		"--bools", "true,false",
		"--ints", "1,2",
		"--int32s", "3,4",
		"--int64s", "5,6",
		"--uints", "7,8",
		"--float32s", "1.5,2.5",
		"--float64s", "3.5,4.5",
		"--durations", "1s,2m",
	))
	l.Slice("strings", "strings", []string(nil), "")
	l.Slice("bools", "bools", []bool(nil), "")
	l.Slice("ints", "ints", []int(nil), "")
	l.Slice("int32s", "int32s", []int32(nil), "")
	l.Slice("int64s", "int64s", []int64(nil), "")
	l.Slice("uints", "uints", []uint(nil), "")
	l.Slice("float32s", "float32s", []float32(nil), "")
	l.Slice("float64s", "float64s", []float64(nil), "")
	l.Slice("durations", "durations", []time.Duration(nil), "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetSlice[string](t, l, "strings"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("strings = %v", got)
	}
	if got := mustGetSlice[bool](t, l, "bools"); len(got) != 2 || !got[0] || got[1] {
		t.Errorf("bools = %v", got)
	}
	if got := mustGetSlice[int](t, l, "ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("ints = %v", got)
	}
	if got := mustGetSlice[int32](t, l, "int32s"); len(got) != 2 || got[0] != 3 || got[1] != 4 {
		t.Errorf("int32s = %v", got)
	}
	if got := mustGetSlice[int64](t, l, "int64s"); len(got) != 2 || got[0] != 5 || got[1] != 6 {
		t.Errorf("int64s = %v", got)
	}
	if got := mustGetSlice[uint](t, l, "uints"); len(got) != 2 || got[0] != 7 || got[1] != 8 {
		t.Errorf("uints = %v", got)
	}
	if got := mustGetSlice[float32](t, l, "float32s"); len(got) != 2 || got[0] != 1.5 || got[1] != 2.5 {
		t.Errorf("float32s = %v", got)
	}
	if got := mustGetSlice[float64](t, l, "float64s"); len(got) != 2 || got[0] != 3.5 || got[1] != 4.5 {
		t.Errorf("float64s = %v", got)
	}
	if got := mustGetSlice[time.Duration](t, l, "durations"); len(got) != 2 ||
		got[0] != time.Second || got[1] != 2*time.Minute {
		t.Errorf("durations = %v", got)
	}
}

func TestSliceNamedTypes(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	l.Slice("named-ints", "named.ints", []namedInt{1, 2}, "")
	l.Slice("named-strings", "named.strings", []namedString{"a", "b"}, "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetSlice[namedInt](t, l, "named.ints"); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("named.ints = %v", got)
	}
	if got := mustGetSlice[namedString](t, l, "named.strings"); len(got) != 2 ||
		got[0] != "a" || got[1] != "b" {
		t.Errorf("named.strings = %v", got)
	}
}

func TestStringMapFlagsAndGet(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs(
		"--labels", "a=b,c=d",
		"--counts", "x=1,y=2",
		"--big-counts", "z=3",
	))
	l.StringMap("labels", "labels", map[string]string{"def": "value"}, "")
	l.StringMap("counts", "counts", map[string]int{"def": 1}, "")
	l.StringMap("big-counts", "big_counts", map[string]int64{"def": 1}, "")
	l.StringMap("waits", "waits", map[string]time.Duration{"def": time.Second}, "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := mustGetStringMap[string](t, l, "labels"); got["a"] != "b" || got["c"] != "d" {
		t.Errorf("labels = %v", got)
	}
	if got := mustGetStringMap[int](t, l, "counts"); got["x"] != 1 || got["y"] != 2 {
		t.Errorf("counts = %v", got)
	}
	if got := mustGetStringMap[int64](t, l, "big_counts"); got["z"] != 3 {
		t.Errorf("big_counts = %v", got)
	}
	if got := mustGetStringMap[time.Duration](t, l, "waits"); got["def"] != time.Second {
		t.Errorf("waits = %v", got)
	}
	if l.FlagSet().Lookup("waits") != nil {
		t.Error("flag --waits registered for a duration map")
	}
}
