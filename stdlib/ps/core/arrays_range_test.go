package core_test

import (
	"reflect"
	"testing"
)

// TestRange covers range(): the ends are inclusive; a descending pair counts
// down with a positive step, as php reads the call; character pairs answer
// single-byte strings; a float anywhere makes every element float.
func TestRange(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		args []any
		want []any
	}{
		{name: "ascending", args: []any{int64(1), int64(4)}, want: []any{int64(1), int64(2), int64(3), int64(4)}},
		{name: "descending", args: []any{int64(5), int64(1), int64(2)}, want: []any{int64(5), int64(3), int64(1)}},
		{name: "one element", args: []any{int64(3), int64(3)}, want: []any{int64(3)}},
		{name: "characters", args: []any{"a", "e", int64(2)}, want: []any{"a", "c", "e"}},
		{name: "a float step", args: []any{int64(1), int64(2), 0.5}, want: []any{1.0, 1.5, 2.0}},
		{name: "digits read as characters", args: []any{"1", "5"}, want: []any{"1", "2", "3", "4", "5"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := callPHP(t, "range", test.args...)
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("%s = %#v, want %#v", test.name, got, test.want)
			}
		})
	}
}
