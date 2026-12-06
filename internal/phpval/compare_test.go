package phpval_test

import (
	"testing"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
)

// want below is the value `$x <=> $y` printed for the same pair.
func TestCompare(t *testing.T) {
	t.Parallel()
	list := func(vals ...any) *model.Array {
		a := model.NewArray()
		for _, v := range vals {
			a.Append(v)
		}
		return a
	}
	assoc := func(key string, val any) *model.Array {
		a := model.NewArray()
		a.Set(key, val)
		return a
	}
	instance := func(class *model.Class, x, y int64) *model.Object {
		o := model.NewObject(class)
		o.SetProp("x", x)
		o.SetProp("y", y)
		return o
	}
	pointClass, pairClass := &model.Class{Name: "Point"}, &model.Class{Name: "Pair"}
	point := func(x, y int64) *model.Object { return instance(pointClass, x, y) }
	pair := func(x, y int64) *model.Object { return instance(pairClass, x, y) }

	cases := []struct {
		x, y any
		want int
	}{
		// numbers
		{10, 9, 1},
		{10, 10, 0},
		{9, 10, -1},
		{10, 9.5, 1},
		{1, 1.0, 0},
		{2.0, "2", 0},

		// a numeric string counts as a number, as sort(explode(...)) needs
		{"10", "9", 1},
		{"10", 9, 1},
		{10, "9", 1},
		{"1e2", "100", 0},
		{" 12 ", "12", 0},
		{"1.", "1", 0},
		{".5", "0.5", 0},

		// PHP's numeric strings stop short of Go's: no hex, no digit
		// separators, no "INF"
		{"0x1A", "26", -1},
		{"1_000", "1000", 1},
		{"INF", "0", 1},
		{"e5", "5e", 1},

		// strings
		{"abc", 10, 1},
		{0, "abc", -1},
		{"abc", "abd", -1},
		{"ABC", "abc", -1},

		// integers past float64's precision keep their digits
		{"9223372036854775807", "9223372036854775806", 1},
		{"9223372036854775808", "9223372036854775807", 1},
		{"18446744073709551616", "18446744073709551617", -1},
		{"9223372036854775808", int64(9223372036854775807), 0},
		{"1e400", "2e400", -1},
		{"1e20", "100000000000000000000", 0},

		// a null compares as "" to that string
		{nil, nil, 0},
		{nil, "a", -1},
		{nil, "", 0},
		{nil, "0", -1},
		{"", nil, 0},

		// null and bool against anything else is truthiness
		{nil, false, 0},
		{nil, 0, 0},
		{nil, 1, -1},
		{true, "abc", 0},
		{false, "0", 0},
		{true, false, 1},
		{true, 1, 0},
		{false, "", 0},
		{true, "0", 1},

		// arrays
		{list(1, 2), list(1, 3), -1},
		{list(1), list(1, 2), -1},
		{list(1, 2), list(1, 2), 0},
		{assoc("a", 1), assoc("b", 1), 1},
		{list(1), 5, 1},
		{5, list(1), -1},
		{model.NewArray(), "", 1},

		// a bool or a null compares an array as its own emptiness
		{model.NewArray(), false, 0},
		{model.NewArray(), nil, 0},
		{list(1), true, 0},
		{model.NewArray(), true, -1},
		{true, model.NewArray(), 1},
		{nil, list(1), -1},

		// two instances of one class compare property by property, and two
		// classes that differ answer 1, php's answer for a pair it cannot
		// order. An instance is greater than an array or a string.
		{point(1, 2), point(1, 2), 0},
		{point(1, 2), point(9, 2), -1},
		{point(9, 2), point(1, 2), 1},
		{point(1, 2), pair(1, 2), 1},
		{pair(1, 2), point(1, 2), 1},
		{point(1, 2), list(1, 2), 1},
		{list(1, 2), point(1, 2), -1},
		{point(1, 2), "s", 1},
		{"s", point(1, 2), -1},
		{point(1, 2), nil, 1},
		{nil, point(1, 2), -1},
	}
	for _, c := range cases {
		if got := phpval.Compare(c.x, c.y); got != c.want {
			t.Errorf("Compare(%#v, %#v) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
}
