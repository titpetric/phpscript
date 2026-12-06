package core_test

import (
	"reflect"
	"testing"
)

// TestArraySearch pins the comparison in_array and array_search share: the
// loose path is phpval.Compare and PHP 8's "a non-numeric string does not equal
// 0" holds, and the strict path compares the Go type first.
func TestArraySearch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		needle any
		hay    any
		strict bool
		want   any
	}{
		{name: "numeric string matches int", needle: "1", hay: []any{int64(1)}, want: int64(0)},
		{name: "numeric string is not identical to int", needle: "1", hay: []any{int64(1)}, strict: true, want: false},
		{name: "zero does not match a word", needle: int64(0), hay: []any{"a"}, want: false},
		{name: "string key is returned", needle: "b", hay: map[string]any{"y": "b"}, want: "y"},
		{name: "int and float differ under strict", needle: int64(1), hay: []any{1.0}, strict: true, want: false},
		{name: "nested array compares by value", needle: []any{"a"}, hay: []any{[]any{"a"}}, strict: true, want: int64(0)},
		{name: "null only matches null under strict", needle: nil, hay: []any{"", nil}, strict: true, want: int64(1)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := callPHP(t, "array_search", tc.needle, tc.hay, tc.strict)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("array_search = %#v, want %#v", got, tc.want)
			}
			found := callPHP(t, "in_array", tc.needle, tc.hay, tc.strict)
			if want := tc.want != false; found != want {
				t.Errorf("in_array = %v, want %v", found, want)
			}
		})
	}
}
