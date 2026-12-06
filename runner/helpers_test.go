package runner_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// mustNew returns a runtime, failing the test on a class map New refuses.
func mustNew(t testing.TB, w io.Writer, opts rt.Options) *rt.Runtime {
	t.Helper()
	r, err := rt.New(w, opts)
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	return r
}

// mustFlatNew returns a flat bytecode runtime, failing the test on a class map New refuses.
func mustFlatNew(t testing.TB, w io.Writer, opts rt.Options) *rt.Runtime {
	t.Helper()
	r, err := rt.NewFlatStack(w, opts)
	if err != nil {
		t.Fatalf("new flat runtime: %v", err)
	}
	return r
}

// lit wraps a value as an expression literal.
func lit(v any) model.Expr { return &model.Lit{Value: v} }

// TestHelpers covers the expression helpers: `.` renders both operands the
// way PHP renders them in a string context, `array()` builds an ordered
// array, and `base[idx]` reads every container a script can index.
func TestHelpers(t *testing.T) {
	t.Parallel()
	r := mustNew(t, nil, rt.Options{})
	scope := rt.NewScope()

	t.Run("concat", func(t *testing.T) {
		for _, tc := range []struct {
			a, b any
			want string
		}{
			{"a", "b", "ab"},
			{"n=", int64(7), "n=7"},
			{true, false, "1"},
			{nil, "x", "x"},
			{2.5, "kg", "2.5kg"},
		} {
			expr := &model.Binary{Op: ".", Left: lit(tc.a), Right: lit(tc.b)}
			got, err := r.Eval(expr, scope)
			if err != nil {
				t.Fatalf("Eval(%#v . %#v): %v", tc.a, tc.b, err)
			}
			if got != tc.want {
				t.Errorf("%#v . %#v = %q, want %q", tc.a, tc.b, got, tc.want)
			}
		}
	})

	t.Run("array", func(t *testing.T) {
		expr := &model.ArrayLit{Items: []model.ArrayItem{
			{Val: lit("first")},
			{Key: lit("name"), Val: lit("ada")},
			{Val: lit("second")},
			{Key: lit("3"), Val: lit("fourth")},
		}}
		value, err := r.Eval(expr, scope)
		if err != nil {
			t.Fatalf("Eval: %v", err)
		}
		out, ok := value.(*model.Array)
		if !ok {
			t.Fatalf("the literal built %T, want an array", value)
		}

		for key, want := range map[any]any{
			int64(0): "first",
			"name":   "ada",
			int64(1): "second",
			int64(3): "fourth",
		} {
			got, ok := out.Get(key)
			if !ok {
				t.Errorf("the array has no entry under %#v", key)
				continue
			}
			if got != want {
				t.Errorf("the array holds %#v under %#v, want %#v", got, key, want)
			}
		}
		if out.Len() != 4 {
			t.Errorf("the array holds %d entries, want 4", out.Len())
		}
	})

	t.Run("index", func(t *testing.T) {
		array := model.NewArray()
		array.Set("name", "ada")
		array.Set(int64(2), "third")

		for _, tc := range []struct {
			name string
			base any
			idx  any
			want any
		}{
			{"an array by name", array, "name", "ada"},
			{"an array by a numeric string", array, "2", "third"},
			{"a missing key", array, "absent", nil},
			{"a string offset", "hello", int64(1), "e"},
			{"a negative string offset", "hello", int64(-1), "o"},
			// An offset past the last byte answers null, as a missing array key
			// does: `isset`, `empty` and `??` all read this value.
			{"a string offset past the end", "hello", int64(10), nil},
			{"a string offset before the start", "hello", int64(-10), nil},
			{"a non-numeric string offset", "hello", "name", nil},
			{"a numeric string offset", "hello", "1", "e"},
			{"bytes", []byte("hello"), int64(0), "h"},
			{"nil", nil, "name", nil},
			{"a Go map", map[string]int{"n": 7}, "n", 7},
			{"a Go map by an int key", map[int]string{3: "third"}, int64(3), "third"},
			{"a Go map miss", map[string]int{"n": 7}, "absent", nil},
			{"a Go slice", []string{"a", "b"}, int64(1), "b"},
			{"a Go slice out of range", []string{"a"}, int64(5), nil},
			{"a value with no index", int64(1), int64(0), nil},
		} {
			expr := &model.Index{Base: lit(tc.base), Index: lit(tc.idx)}
			got, err := r.Eval(expr, scope)
			if err != nil {
				t.Errorf("%s: Eval: %v", tc.name, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%s: index = %#v, want %#v", tc.name, got, tc.want)
			}
		}
	})
}
