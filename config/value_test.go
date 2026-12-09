package config

import (
	"testing"
	"time"
)

type namedFloat float64

func TestGenericDefaults(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	l.Value("str", "str", "default", "")
	l.Value("bool", "bool", true, "")
	l.Value("int", "int", 1, "")
	l.Value("int8", "int8", int8(2), "")
	l.Value("int16", "int16", int16(3), "")
	l.Value("int32", "int32", int32(4), "")
	l.Value("int64", "int64", int64(5), "")
	l.Value("uint", "uint", uint(6), "")
	l.Value("uint8", "uint8", uint8(7), "")
	l.Value("uint16", "uint16", uint16(8), "")
	l.Value("uint32", "uint32", uint32(9), "")
	l.Value("uint64", "uint64", uint64(10), "")
	l.Value("float32", "float32", float32(1.5), "")
	l.Value("float64", "float64", float64(2.5), "")
	l.Value("duration", "duration", time.Second, "")
	l.Slice("strings", "strings", []string{"a"}, "")
	l.Slice("bools", "bools", []bool{true}, "")
	l.Slice("ints", "ints", []int{1}, "")
	l.Slice("int32s", "int32s", []int32{2}, "")
	l.Slice("int64s", "int64s", []int64{3}, "")
	l.Slice("uints", "uints", []uint{4}, "")
	l.Slice("float32s", "float32s", []float32{1.5}, "")
	l.Slice("float64s", "float64s", []float64{2.5}, "")
	l.Slice("durations", "durations", []time.Duration{time.Minute}, "")
	l.StringMap("labels", "labels", map[string]string{"a": "b"}, "")
	l.StringMap("counts", "counts", map[string]int{"x": 1}, "")
	l.StringMap("big", "big", map[string]int64{"y": 2}, "")
	l.StringMap("waits", "waits", map[string]time.Duration{"fast": time.Second}, "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.GetValue[string]("str"); got != "default" {
		t.Errorf("str = %q", got)
	}
	if got := l.GetValue[bool]("bool"); !got {
		t.Error("bool = false")
	}
	if got := l.GetValue[int]("int"); got != 1 {
		t.Errorf("int = %d", got)
	}
	if got := l.GetValue[int8]("int8"); got != 2 {
		t.Errorf("int8 = %d", got)
	}
	if got := l.GetValue[int16]("int16"); got != 3 {
		t.Errorf("int16 = %d", got)
	}
	if got := l.GetValue[int32]("int32"); got != 4 {
		t.Errorf("int32 = %d", got)
	}
	if got := l.GetValue[int64]("int64"); got != 5 {
		t.Errorf("int64 = %d", got)
	}
	if got := l.GetValue[uint]("uint"); got != 6 {
		t.Errorf("uint = %d", got)
	}
	if got := l.GetValue[uint8]("uint8"); got != 7 {
		t.Errorf("uint8 = %d", got)
	}
	if got := l.GetValue[uint16]("uint16"); got != 8 {
		t.Errorf("uint16 = %d", got)
	}
	if got := l.GetValue[uint32]("uint32"); got != 9 {
		t.Errorf("uint32 = %d", got)
	}
	if got := l.GetValue[uint64]("uint64"); got != 10 {
		t.Errorf("uint64 = %d", got)
	}
	if got := l.GetValue[float32]("float32"); got != 1.5 {
		t.Errorf("float32 = %v", got)
	}
	if got := l.GetValue[float64]("float64"); got != 2.5 {
		t.Errorf("float64 = %v", got)
	}
	if got := l.GetValue[time.Duration]("duration"); got != time.Second {
		t.Errorf("duration = %v", got)
	}

	if got := l.GetSlice[string]("strings"); len(got) != 1 || got[0] != "a" {
		t.Errorf("strings = %v", got)
	}
	if got := l.GetSlice[bool]("bools"); len(got) != 1 || !got[0] {
		t.Errorf("bools = %v", got)
	}
	if got := l.GetSlice[int]("ints"); len(got) != 1 || got[0] != 1 {
		t.Errorf("ints = %v", got)
	}
	if got := l.GetSlice[int32]("int32s"); len(got) != 1 || got[0] != 2 {
		t.Errorf("int32s = %v", got)
	}
	if got := l.GetSlice[int64]("int64s"); len(got) != 1 || got[0] != 3 {
		t.Errorf("int64s = %v", got)
	}
	if got := l.GetSlice[uint]("uints"); len(got) != 1 || got[0] != 4 {
		t.Errorf("uints = %v", got)
	}
	if got := l.GetSlice[float32]("float32s"); len(got) != 1 || got[0] != 1.5 {
		t.Errorf("float32s = %v", got)
	}
	if got := l.GetSlice[float64]("float64s"); len(got) != 1 || got[0] != 2.5 {
		t.Errorf("float64s = %v", got)
	}
	if got := l.GetSlice[time.Duration]("durations"); len(got) != 1 || got[0] != time.Minute {
		t.Errorf("durations = %v", got)
	}

	if got := l.GetStringMap[string]("labels"); got["a"] != "b" {
		t.Errorf("labels = %v", got)
	}
	if got := l.GetStringMap[int]("counts"); got["x"] != 1 {
		t.Errorf("counts = %v", got)
	}
	if got := l.GetStringMap[int64]("big"); got["y"] != 2 {
		t.Errorf("big = %v", got)
	}
	if got := l.GetStringMap[time.Duration]("waits"); got["fast"] != time.Second {
		t.Errorf("waits = %v", got)
	}
}

func TestTypedUintMethods(t *testing.T) {
	isolate(t)

	l := New("app", WithArgs())
	l.Uint("uint", "uint", 3, "")
	l.Uint64("uint64", "uint64", 4, "")
	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := l.GetUint("uint"); got != 3 {
		t.Errorf("GetUint = %d", got)
	}
	if got := l.GetUint64("uint64"); got != 4 {
		t.Errorf("GetUint64 = %d", got)
	}
}

func TestValueAndGetValue(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV_INT", "42")

	l := New("app", WithArgs(
		"--str", "flag-str",
		"--bool", "true",
		"--int", "-1",
		"--int8", "-2",
		"--int16", "-3",
		"--int32", "-4",
		"--int64", "-5",
		"--uint", "1",
		"--uint8", "2",
		"--uint16", "3",
		"--uint32", "4",
		"--uint64", "5",
		"--float32", "1.5",
		"--float64", "2.5",
		"--duration", "1s",
	))
	l.Value("str", "str", "def", "")
	l.Value("bool", "bool", false, "")
	l.Value("int", "int", 0, "")
	l.Value("int8", "int8", int8(0), "")
	l.Value("int16", "int16", int16(0), "")
	l.Value("int32", "int32", int32(0), "")
	l.Value("int64", "int64", int64(0), "")
	l.Value("uint", "uint", uint(0), "")
	l.Value("uint8", "uint8", uint8(0), "")
	l.Value("uint16", "uint16", uint16(0), "")
	l.Value("uint32", "uint32", uint32(0), "")
	l.Value("uint64", "uint64", uint64(0), "")
	l.Value("float32", "float32", float32(0), "")
	l.Value("float64", "float64", float64(0), "")
	l.Value("duration", "duration", time.Duration(0), "")
	l.Value("env-int", "env.int", 0, "")
	l.Value("named-float", "named.float", namedFloat(0), "")

	if err := l.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := l.GetValue[string]("str"); got != "flag-str" {
		t.Errorf("str = %q", got)
	}
	if got := l.GetValue[bool]("bool"); !got {
		t.Error("bool = false")
	}
	if got := l.GetValue[int]("int"); got != -1 {
		t.Errorf("int = %d", got)
	}
	if got := l.GetValue[int8]("int8"); got != -2 {
		t.Errorf("int8 = %d", got)
	}
	if got := l.GetValue[int16]("int16"); got != -3 {
		t.Errorf("int16 = %d", got)
	}
	if got := l.GetValue[int32]("int32"); got != -4 {
		t.Errorf("int32 = %d", got)
	}
	if got := l.GetValue[int64]("int64"); got != -5 {
		t.Errorf("int64 = %d", got)
	}
	if got := l.GetValue[uint]("uint"); got != 1 {
		t.Errorf("uint = %d", got)
	}
	if got := l.GetValue[uint8]("uint8"); got != 2 {
		t.Errorf("uint8 = %d", got)
	}
	if got := l.GetValue[uint16]("uint16"); got != 3 {
		t.Errorf("uint16 = %d", got)
	}
	if got := l.GetValue[uint32]("uint32"); got != 4 {
		t.Errorf("uint32 = %d", got)
	}
	if got := l.GetValue[uint64]("uint64"); got != 5 {
		t.Errorf("uint64 = %d", got)
	}
	if got := l.GetValue[float32]("float32"); got != 1.5 {
		t.Errorf("float32 = %v", got)
	}
	if got := l.GetValue[float64]("float64"); got != 2.5 {
		t.Errorf("float64 = %v", got)
	}
	if got := l.GetValue[time.Duration]("duration"); got != time.Second {
		t.Errorf("duration = %v", got)
	}
	if got := l.GetValue[int]("env.int"); got != 42 {
		t.Errorf("env.int = %d", got)
	}
	if got := l.GetValue[namedFloat]("named.float"); got != 0 {
		t.Errorf("named.float = %v", got)
	}
}
