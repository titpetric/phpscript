package core_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// callPHP resolves a function the stdlib installs and calls it.
func callPHP(t *testing.T, name string, args ...any) any {
	t.Helper()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	fn, ok := rt.Callable(name)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	got, err := fn(args...)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return got
}

// setArray builds an array from alternating keys and values.
func setArray(pairs ...any) *model.Array {
	out := model.NewArray()
	for i := 0; i+1 < len(pairs); i += 2 {
		out.Set(pairs[i], pairs[i+1])
	}
	return out
}

// entries reads an array back as alternating keys and values.
func entries(a *model.Array) []any {
	var out []any
	a.Range(func(k, v any) bool {
		out = append(out, k, v)
		return true
	})
	return out
}

// TestArrayValues covers array_key_exists, array_sum, array_flip and array_reverse.
func TestArrayValues(t *testing.T) {
	t.Parallel()

	t.Run("array_key_exists holds null", func(t *testing.T) {
		array := model.NewArray()
		array.Set("a", nil)

		if got := callPHP(t, "array_key_exists", "a", array); got != true {
			t.Error("array_key_exists is false for a key holding null")
		}
		if got := callPHP(t, "array_key_exists", "b", array); got != false {
			t.Error("array_key_exists is true for a key nothing set")
		}
	})

	t.Run("array_sum promotes", func(t *testing.T) {
		if got := callPHP(t, "array_sum", []any{int64(1), int64(2)}); got != int64(3) {
			t.Errorf("array_sum of integers = %#v, want int64(3)", got)
		}
		if got := callPHP(t, "array_sum", []any{int64(1), 2.5, "3"}); got != 6.5 {
			t.Errorf("array_sum with a float = %#v, want 6.5", got)
		}
		if got := callPHP(t, "array_sum", model.NewArray()); got != int64(0) {
			t.Errorf("array_sum of an empty array = %#v, want int64(0)", got)
		}
	})

	t.Run("flip and reverse", func(t *testing.T) {
		source := setArray("a", int64(1), "b", int64(2))

		flipped, ok := callPHP(t, "array_flip", source).(*model.Array)
		if !ok {
			t.Fatalf("array_flip answered %T, want an array", flipped)
		}
		if value, _ := flipped.Get(int64(1)); value != "a" {
			t.Errorf("array_flip put %#v under 1, want a", value)
		}

		reversed, ok := callPHP(t, "array_reverse", []any{int64(1), int64(2), int64(3)}).([]any)
		if !ok {
			t.Fatalf("array_reverse of a list answered %T, want a slice", reversed)
		}
		if reversed[0] != int64(3) {
			t.Errorf("array_reverse put %#v first, want 3", reversed[0])
		}

		kept, ok := callPHP(t, "array_reverse", source, true).(*model.Array)
		if !ok {
			t.Fatalf("array_reverse with preserve_keys answered %T", kept)
		}
		if value, _ := kept.Get("b"); value != int64(2) {
			t.Errorf("array_reverse with preserve_keys dropped the string key")
		}
	})
}
