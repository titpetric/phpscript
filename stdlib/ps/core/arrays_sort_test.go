package core_test

import (
	"reflect"
	"testing"
)

// TestArraySort covers the key-preserving sorts: each keeps every key attached
// to its value while the entries move.
func TestArraySort(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		fn    string
		array []any
		want  []any
	}{
		{
			name:  "ksort",
			fn:    "ksort",
			array: []any{"b", int64(2), "a", int64(1), "c", int64(3)},
			want:  []any{"a", int64(1), "b", int64(2), "c", int64(3)},
		},
		{
			name:  "krsort",
			fn:    "krsort",
			array: []any{"a", int64(1), "c", int64(3), "b", int64(2)},
			want:  []any{"c", int64(3), "b", int64(2), "a", int64(1)},
		},
		{
			name:  "asort",
			fn:    "asort",
			array: []any{"x", int64(3), "y", int64(1), "z", int64(2)},
			want:  []any{"y", int64(1), "z", int64(2), "x", int64(3)},
		},
		{
			name:  "arsort",
			fn:    "arsort",
			array: []any{"x", int64(1), "y", int64(3), "z", int64(2)},
			want:  []any{"y", int64(3), "z", int64(2), "x", int64(1)},
		},
		{
			name:  "ksort keeps sparse int keys",
			fn:    "ksort",
			array: []any{int64(5), "five", int64(2), "two", int64(9), "nine"},
			want:  []any{int64(2), "two", int64(5), "five", int64(9), "nine"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			array := setArray(tc.array...)
			if got := callPHP(t, tc.fn, array); got != true {
				t.Errorf("%s() = %v on an array", tc.fn, got)
			}
			if got := entries(array); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("%s left %v, want %v", tc.fn, got, tc.want)
			}
		})
	}
}
