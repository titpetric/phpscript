package ps_test

import (
	"math"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
)

func TestUnserializeIntegers(t *testing.T) {
	t.Parallel()
	if got := callPHP(t, "unserialize", "i:+1;"); got != int64(1) {
		t.Errorf("i:+1; = %#v, want 1", got)
	}
	if got := callPHP(t, "unserialize", "i:9223372036854775808;"); got != int64(math.MaxInt64) {
		t.Errorf("overflow = %#v, want MaxInt64", got)
	}
	if got := callPHP(t, "unserialize", "i:-9223372036854775809;"); got != int64(math.MinInt64) {
		t.Errorf("underflow = %#v, want MinInt64", got)
	}
	for _, input := range []string{"i:;", "i: 1;", "i:12x;", "i:--1;"} {
		if got := callPHP(t, "unserialize", input); got != false {
			t.Errorf("%s = %#v, want false", input, got)
		}
	}
}

func TestUnserializeFloats(t *testing.T) {
	t.Parallel()
	if got := callPHP(t, "unserialize", "d:INF;"); got != math.Inf(1) {
		t.Errorf("INF = %#v", got)
	}
	if got := callPHP(t, "unserialize", "d:-INF;"); got != math.Inf(-1) {
		t.Errorf("-INF = %#v", got)
	}
	if got, ok := callPHP(t, "unserialize", "d:NAN;").(float64); !ok || !math.IsNaN(got) {
		t.Errorf("NAN = %#v", got)
	}
	if got := callPHP(t, "unserialize", "d:1e-5;"); got != 1e-5 {
		t.Errorf("1e-5 = %#v", got)
	}
	if got := callPHP(t, "unserialize", "d:.5;"); got != 0.5 {
		t.Errorf(".5 = %#v", got)
	}
	for _, input := range []string{"d:inf;", "d:0x1;", "d: 1.5;", "d:1e;", "d:.;"} {
		if got := callPHP(t, "unserialize", input); got != false {
			t.Errorf("%s = %#v, want false", input, got)
		}
	}
}

func TestUnserializeStringsAndKeys(t *testing.T) {
	t.Parallel()
	if got := callPHP(t, "unserialize", "s:3:\"a\x00b\";"); got != "a\x00b" {
		t.Errorf("binary string = %q", got)
	}
	if got := callPHP(t, "unserialize", "s:2:\"\xc3\xa9\";"); got != "é" {
		t.Errorf("utf8 string = %q", got)
	}
	array, ok := callPHP(t, "unserialize", `a:4:{s:2:"10";i:1;s:2:"-1";i:2;s:2:"01";i:3;s:3:"0.0";i:4;}`).(*model.Array)
	if !ok {
		t.Fatalf("array decode returned %T", array)
	}
	for _, key := range []any{int64(10), int64(-1), "01", "0.0"} {
		if _, found := array.Get(key); !found {
			t.Errorf("missing key %#v in %v", key, array.Keys())
		}
	}
}

func TestUnserializeBooleanAndStringErrors(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"b:01;", "b:;", `s:2:"a";`, `s:1:"ab";`} {
		if got := callPHP(t, "unserialize", input); got != false {
			t.Errorf("%s = %#v, want false", input, got)
		}
	}
	got := callPHP(t, "unserialize", "s:1:\"é\";")
	if got != false {
		t.Errorf("byte length mismatch = %#v, want false", got)
	}
	if !strings.Contains(runPHP(t, `<?php var_dump(unserialize(null));`), "bool(false)") {
		t.Error("null input was not rejected")
	}
}
