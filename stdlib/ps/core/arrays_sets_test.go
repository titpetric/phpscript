package core_test

import (
	"reflect"
	"testing"

	"github.com/titpetric/phpscript/model"
)

// TestArraySets covers array_combine, array_diff, array_intersect and the
// key-edge readers.
func TestArraySets(t *testing.T) {
	t.Parallel()

	t.Run("combine pairs in order", func(t *testing.T) {
		got := callPHP(t, "array_combine", []any{"b", "a"}, setArray("b", int64(2), "a", int64(1)))
		combined, ok := got.(*model.Array)
		if !ok {
			t.Fatalf("array_combine answered %T, want an array", got)
		}
		if want := []any{"b", int64(2), "a", int64(1)}; !reflect.DeepEqual(entries(combined), want) {
			t.Errorf("array_combine = %v, want %v", entries(combined), want)
		}

		got = callPHP(t, "array_combine", []string{"x", "y"}, []string{"p", "q"})
		if combined, ok := got.(*model.Array); !ok || combined.Len() != 2 {
			t.Errorf("array_combine of two string lists answered %#v", got)
		}

		got = callPHP(t, "array_combine", model.NewArray(), model.NewArray())
		if combined, ok := got.(*model.Array); !ok || combined.Len() != 0 {
			t.Errorf("array_combine of empty arrays answered %#v", got)
		}
	})

	t.Run("diff and intersect by value", func(t *testing.T) {
		list := setArray(int64(0), int64(1), int64(1), int64(2), int64(2), int64(3))

		got := callPHP(t, "array_diff", list, setArray(int64(0), int64(2)), setArray(int64(0), int64(3)))
		if arr, ok := got.(*model.Array); !ok {
			t.Fatalf("array_diff answered %T", got)
		} else if want := []any{int64(0), int64(1)}; !reflect.DeepEqual(entries(arr), want) {
			t.Errorf("array_diff = %v, want %v", entries(arr), want)
		}

		got = callPHP(t, "array_intersect", list, setArray(int64(0), int64(2), int64(1), int64(3)), setArray(int64(0), int64(3)))
		if arr, ok := got.(*model.Array); !ok {
			t.Fatalf("array_intersect answered %T", got)
		} else if want := []any{int64(2), int64(3)}; !reflect.DeepEqual(entries(arr), want) {
			t.Errorf("array_intersect = %v, want %v", entries(arr), want)
		}

		got = callPHP(t, "array_diff", list, []any{})
		if arr, ok := got.(*model.Array); !ok {
			t.Fatalf("array_diff with no other array answered %T", got)
		} else if want := entries(list); !reflect.DeepEqual(entries(arr), want) {
			t.Errorf("array_diff with no other array = %v, want %v", entries(arr), want)
		}

		zero := setArray(int64(0), int64(0))
		got = callPHP(t, "array_diff", zero, setArray(int64(0), "0"))
		if arr, ok := got.(*model.Array); !ok {
			t.Fatalf("array_diff answered %T", got)
		} else if got := entries(arr); got != nil {
			t.Errorf("array_diff([0], [\"0\"]) = %v, want nothing: values compare as strings", got)
		}
	})

	t.Run("diff and intersect by key", func(t *testing.T) {
		named := setArray(int64(1), "a", "b", "c")
		others := []any{map[string]any{"1": "z"}}

		got := callPHP(t, "array_intersect_key", named, others[0])
		if arr, ok := got.(*model.Array); !ok {
			t.Fatalf("array_intersect_key answered %T", got)
		} else if want := []any{int64(1), "a"}; !reflect.DeepEqual(entries(arr), want) {
			t.Errorf("array_intersect_key() = %#v, want %#v", entries(arr), want)
		}

		got = callPHP(t, "array_diff_key", named, others[0])
		if arr, ok := got.(*model.Array); !ok {
			t.Fatalf("array_diff_key answered %T", got)
		} else if want := []any{"b", "c"}; !reflect.DeepEqual(entries(arr), want) {
			t.Errorf("array_diff_key() = %#v, want %#v", entries(arr), want)
		}
	})

	t.Run("key edges", func(t *testing.T) {
		sparse := setArray(int64(7), "a", "name", "b", int64(2), "c")

		if got := callPHP(t, "array_key_first", sparse); got != int64(7) {
			t.Errorf("array_key_first() = %#v, want int64(7)", got)
		}
		if got := callPHP(t, "array_key_last", sparse); got != int64(2) {
			t.Errorf("array_key_last() = %#v, want int64(2)", got)
		}
		if got := callPHP(t, "array_key_first", model.NewArray()); got != nil {
			t.Errorf("array_key_first() on an empty array = %#v, want nil", got)
		}
		if got := callPHP(t, "array_key_last", model.NewArray()); got != nil {
			t.Errorf("array_key_last() on an empty array = %#v, want nil", got)
		}
	})
}
