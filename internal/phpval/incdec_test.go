package phpval_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/titpetric/phpscript/internal/phpval"
)

func TestIncrement(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   any
		want any
	}{
		{int64(5), int64(6)},
		{1.5, 2.5},
		{nil, int64(1)},
		{true, true},
		{false, false},
		{"5", int64(6)},
		{"5.5", 6.5},
		{"1e2", 101.0},
		{" 5", int64(6)},
		{"a", "b"},
		{"z", "aa"},
		{"Az", "Ba"},
		{"a9", "b0"},
		{"Zz9", "AAa0"},
		{"", "1"},
		{"a-b", "a-c"},
		{"a-z", "a-a"},
		{"-z", "-a"},
		{"9z", "10a"},
		{" z", " a"},
		{"ab-", "ab-"},
		{int64(math.MaxInt64), float64(math.MaxInt64) + 1},
	}
	for _, tc := range cases {
		if got := phpval.Increment(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Increment(%#v) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
}

func TestDecrement(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   any
		want any
	}{
		{int64(5), int64(4)},
		{2.5, 1.5},
		{nil, nil},
		{true, true},
		{"6", int64(5)},
		{"5.5", 4.5},
		{"a", "a"},
		{"", int64(-1)},
		{int64(math.MinInt64), float64(math.MinInt64) - 1},
	}
	for _, tc := range cases {
		if got := phpval.Decrement(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Decrement(%#v) = %#v, want %#v", tc.in, got, tc.want)
		}
	}
}

func TestStringNumber(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want any
		ok   bool
	}{
		{in: "5", want: int64(5), ok: true},
		{in: "-7", want: int64(-7), ok: true},
		{in: "+7", want: int64(7), ok: true},
		{in: "5.5", want: 5.5, ok: true},
		{in: "1e2", want: 100.0, ok: true},
		{in: "1E+2", want: 100.0, ok: true},
		{in: ".5", want: 0.5, ok: true},
		{in: "5.", want: 5.0, ok: true},
		{in: " 5", want: int64(5), ok: true},
		{in: "5 ", want: int64(5), ok: true},
		{in: "  12  ", want: int64(12), ok: true},
		{in: ""},
		{in: " "},
		{in: "abc"},
		{in: "0x1A"},
		{in: "1_000"},
		{in: "5a"},
		{in: "."},
		{in: "-"},
	}
	for _, tc := range cases {
		got, ok := phpval.StringNumber(tc.in)
		if !reflect.DeepEqual(got, tc.want) || ok != tc.ok {
			t.Errorf("StringNumber(%q) = %#v, %t, want %#v, %t", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
