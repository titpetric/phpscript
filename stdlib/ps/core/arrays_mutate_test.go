package core_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
)

// TestArrayMerge covers both key regimes, the copy array_merge makes, and the
// appendable result.
func TestArrayMerge(t *testing.T) {
	t.Parallel()

	assoc := model.NewArray()
	assoc.Set("a", 1)
	assoc.Set("b", 2)

	list := model.NewArray()
	list.Append("x")
	list.Append("y")

	sparse := model.NewArray()
	sparse.Set(int64(3), "three")

	t.Run("shapes", func(t *testing.T) {
		cases := []struct {
			name     string
			args     []any
			wantList []any
			wantMap  map[string]any
			wantKeys []any
		}{
			{
				name:     "two string lists",
				args:     []any{[]string{"a", "b"}, []string{"c"}},
				wantList: []any{"a", "b", "c"},
			},
			{
				name:     "generic slice and list array",
				args:     []any{[]any{"q"}, list},
				wantList: []any{"q", "x", "y"},
			},
			{
				name:     "no arguments",
				wantList: []any{},
			},
			{
				name:     "nil argument",
				args:     []any{nil, []string{"a"}},
				wantList: []any{"a"},
			},
			{
				name:     "string keys keep the array",
				args:     []any{assoc, []string{"tail"}},
				wantMap:  map[string]any{"a": 1, "b": 2},
				wantKeys: []any{"a", "b", int64(0)},
			},
			{
				name:     "map argument keeps the array",
				args:     []any{map[string]any{"k": "v"}},
				wantMap:  map[string]any{"k": "v"},
				wantKeys: []any{"k"},
			},
			{
				name:     "sparse int keys keep the array",
				args:     []any{sparse, []string{"tail"}},
				wantKeys: []any{int64(0), int64(1)},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				arr, ok := callPHP(t, "array_merge", tc.args...).(*model.Array)
				if !ok {
					t.Fatalf("array_merge returned %T, want *model.Array", arr)
				}
				if tc.wantList != nil {
					keys := arr.Keys()
					for i, key := range keys {
						if key != int64(i) {
							t.Fatalf("array_merge keys = %v, want the dense 0..n-1 list", keys)
						}
					}
					got := entries(arr)
					if len(got) != 2*len(tc.wantList) {
						t.Fatalf("array_merge = %v, want %v", got, tc.wantList)
					}
					for i, want := range tc.wantList {
						if got[2*i+1] != want {
							t.Fatalf("array_merge element %d = %v, want %v", i, got[2*i+1], want)
						}
					}
					return
				}
				for k, want := range tc.wantMap {
					if v, ok := arr.Get(k); !ok || v != want {
						t.Errorf("array_merge[%q] = %v (%v), want %v", k, v, ok, want)
					}
				}
				if tc.wantKeys != nil {
					keys := arr.Keys()
					if len(keys) != len(tc.wantKeys) {
						t.Fatalf("array_merge keys = %v, want %v", keys, tc.wantKeys)
					}
					for i := range keys {
						if keys[i] != tc.wantKeys[i] {
							t.Fatalf("array_merge keys = %v, want %v", keys, tc.wantKeys)
						}
					}
				}
			})
		}
	})

	t.Run("copies inputs", func(t *testing.T) {
		src := []any{"a", "b"}
		out, ok := callPHP(t, "array_merge", src).(*model.Array)
		if !ok {
			t.Fatalf("array_merge returned %T, want *model.Array", out)
		}
		out.Set(int64(0), "changed")
		if src[0] != "a" {
			t.Errorf("array_merge aliased its argument: src = %v", src)
		}
	})

	t.Run("result is appendable", func(t *testing.T) {
		out, ok := callPHP(t, "array_merge", []string{"a"}, []string{"b"}).(*model.Array)
		if !ok {
			t.Fatalf("array_merge returned a non-appendable shape")
		}
		out.Append("z")
		if got := out.Len(); got != 3 {
			t.Fatalf("Len after append = %d, want 3", got)
		}
		if v, ok := out.Get(int64(2)); !ok || v != "z" {
			t.Errorf("appended element = %v (%v), want z", v, ok)
		}
	})
}
