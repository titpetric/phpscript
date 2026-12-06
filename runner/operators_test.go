package runner_test

import (
	"errors"
	"math"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestOperators covers the comparison, arithmetic and bitwise operators as a
// script sees them: the sign `<=>` answers, the loose operators, identity,
// PHP's arithmetic and its division by zero, array union, and bitwise work on
// integers and strings.
func TestOperators(t *testing.T) {
	t.Parallel()
	r := mustNew(t, nil, rt.Options{})
	scope := rt.NewScope()

	binary := func(t *testing.T, op string, a, b any) (any, error) {
		t.Helper()
		return r.Eval(&model.Binary{Op: op, Left: lit(a), Right: lit(b)}, scope)
	}
	unary := func(t *testing.T, op string, value any) (any, error) {
		t.Helper()
		return r.Eval(&model.Unary{Op: op, X: lit(value)}, scope)
	}

	t.Run("spaceship", func(t *testing.T) {
		nan := math.NaN()
		for _, tc := range []struct {
			a, b any
			want int64
		}{
			{int64(1), int64(2), -1},
			{int64(2), int64(1), 1},
			{"a", "a", 0},
			{"10", "9", 1},
			{1.5, int64(1), 1},
			{nil, false, 0},
			{true, false, 1},
			{nan, int64(1), 1},
			{int64(1), nan, 1},
			{nan, nil, 1},
			{nan, false, 1},
		} {
			got, err := binary(t, "<=>", tc.a, tc.b)
			if err != nil {
				t.Errorf("%#v <=> %#v: %v", tc.a, tc.b, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%#v <=> %#v = %v, want %d", tc.a, tc.b, got, tc.want)
			}
		}
	})

	t.Run("compare", func(t *testing.T) {
		nan := math.NaN()
		for _, tc := range []struct {
			op   string
			a, b any
			want bool
		}{
			{"==", nil, int64(0), true},
			{"==", nil, "", true},
			{"==", nil, false, true},
			{"==", "1", "01", true},
			{"==", "1", "1x", false},
			{"!=", int64(1), int64(2), true},
			{"<", int64(1), int64(2), true},
			{"<=", int64(2), int64(2), true},
			{">", int64(3), int64(2), true},
			{">=", int64(2), int64(2), true},
			{"==", nan, int64(1), false},
			{"<", nan, int64(1), false},
			{">", nan, int64(1), false},
			{"!=", nan, int64(1), true},
			{"==", nan, true, true},
			{"===", int64(1), 1.0, false},
			{"!==", int64(1), 1.0, true},
		} {
			got, err := binary(t, tc.op, tc.a, tc.b)
			if err != nil {
				t.Errorf("%q %#v %#v: %v", tc.op, tc.a, tc.b, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%q %#v %#v = %v, want %v", tc.op, tc.a, tc.b, got, tc.want)
			}
		}
	})

	t.Run("identical", func(t *testing.T) {
		first := model.NewArray()
		first.Append(int64(1))
		second := model.NewArray()
		second.Append(int64(1))
		reordered := model.NewArray()
		reordered.Set("b", int64(2))
		reordered.Set("a", int64(1))
		ordered := model.NewArray()
		ordered.Set("a", int64(1))
		ordered.Set("b", int64(2))
		obj := model.NewObject(&model.Class{Name: "Store"})

		for _, tc := range []struct {
			name string
			a, b any
			want bool
		}{
			{"null against null", nil, nil, true},
			{"null against zero", nil, int64(0), false},
			{"int64 against float", int64(1), 1.0, false},
			{"two equal floats", 2.5, 2.5, true},
			{"bytes against a string", []byte("ab"), "ab", true},
			{"a string against bytes", "ab", []byte("ab"), true},
			{"two equal arrays", first, second, true},
			{"the same array", first, first, true},
			{"arrays in another order", ordered, reordered, false},
			{"the same object", obj, obj, true},
			{"two objects of one class", obj, model.NewObject(obj.Class), false},
			{"two equal slices", []string{"a"}, []string{"a"}, true},
			{"two different slices", []string{"a"}, []string{"b"}, false},
			{"a slice against nil", []string{"a"}, nil, false},
			{"two bools", true, true, true},
		} {
			got, err := binary(t, "===", tc.a, tc.b)
			if err != nil {
				t.Errorf("%s: %v", tc.name, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%s: === = %v, want %v", tc.name, got, tc.want)
			}
		}
	})

	t.Run("arithmetic", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			op   string
			a, b any
			want any
		}{
			{"integer addition", "+", int64(2), int64(3), int64(5)},
			{"a float operand", "+", int64(2), 0.5, 2.5},
			{"a float string", "+", "5.5", int64(1), 6.5},
			{"exponent syntax", "*", "1e2", int64(2), 200.0},
			{"subtraction", "-", int64(2), int64(3), int64(-1)},
			{"modulo", "%", int64(7), int64(3), int64(1)},
			{"modulo truncates", "%", 7.9, int64(3), int64(1)},
			{"integer power", "**", int64(2), int64(10), int64(1024)},
			{"a negative exponent", "**", int64(2), int64(-1), 0.5},
			{"overflow becomes float", "+", int64(math.MaxInt64), int64(1), float64(math.MaxInt64) + 1},
		} {
			got, err := binary(t, tc.op, tc.a, tc.b)
			if err != nil {
				t.Errorf("%s: %v", tc.name, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%s: %q = %#v, want %#v", tc.name, tc.op, got, tc.want)
			}
		}
	})

	t.Run("division by zero", func(t *testing.T) {
		for _, tc := range []struct {
			op      string
			a, b    any
			message string
		}{
			{"/", int64(1), int64(0), "Division by zero"},
			{"%", int64(1), int64(0), "Modulo by zero"},
			{"/", 1.0, int64(0), "Division by zero"},
			{"/", int64(1), 0.0, "Division by zero"},
			{"%", 1.5, int64(0), "Modulo by zero"},
			{"/", int64(1), "0", "Division by zero"},
			{"/", int64(1), false, "Division by zero"},
			{"/", int64(1), nil, "Division by zero"},
		} {
			_, err := binary(t, tc.op, tc.a, tc.b)
			var zero *rt.DivisionByZeroError
			if !errors.As(err, &zero) {
				t.Errorf("%q %#v %#v = %v, want a DivisionByZeroError", tc.op, tc.a, tc.b, err)
				continue
			}
			if zero.Message != tc.message {
				t.Errorf("%q %#v %#v says %q, want %q", tc.op, tc.a, tc.b, zero.Message, tc.message)
			}
		}
	})

	t.Run("union", func(t *testing.T) {
		left := model.NewArray()
		left.Append(int64(1))
		left.Append(int64(2))
		right := model.NewArray()
		right.Append(int64(9))
		right.Append(int64(9))
		right.Append(int64(9))

		union, err := binary(t, "+", left, right)
		if err != nil {
			t.Fatalf("+ between two arrays: %v", err)
		}
		out, ok := union.(*model.Array)
		if !ok {
			t.Fatalf("the union answered %T, want an array", union)
		}
		if out.Len() != 3 {
			t.Fatalf("the union has %d entries, want 3", out.Len())
		}
		for key, want := range map[int64]any{0: int64(1), 1: int64(2), 2: int64(9)} {
			if value, _ := out.Get(key); value != want {
				t.Errorf("the union holds %#v at key %d, want %#v", value, key, want)
			}
		}
	})

	t.Run("bitwise", func(t *testing.T) {
		for _, tc := range []struct {
			op   string
			a, b any
			want any
		}{
			{"&", int64(6), int64(3), int64(2)},
			{"|", int64(6), int64(3), int64(7)},
			{"^", int64(6), int64(3), int64(5)},
			{"|", "a", "b", "c"},
			{"&", "abc", "abd", "ab`"},
			{"|", "ab", "abcd", "abcd"},
			{"^", "ab", "abcd", "\x00\x00"},
			{"<<", int64(1), int64(3), int64(8)},
			{">>", int64(-8), int64(1), int64(-4)},
			{"<<", int64(1), int64(64), int64(0)},
			{">>", int64(-1), int64(64), int64(-1)},
		} {
			got, err := binary(t, tc.op, tc.a, tc.b)
			if err != nil {
				t.Errorf("%q %#v %#v: %v", tc.op, tc.a, tc.b, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%q %#v %#v = %#v, want %#v", tc.op, tc.a, tc.b, got, tc.want)
			}
		}

		if _, err := binary(t, "<<", int64(1), int64(-1)); err == nil {
			t.Error("a negative shift count reported no error")
		}
	})

	t.Run("bit not", func(t *testing.T) {
		if got, want := mustUnary(t, unary, "~", "A"), "\xbe"; got != want {
			t.Errorf("~%q = %q, want %q", "A", got, want)
		}
		if got, want := mustUnary(t, unary, "~", int64(5)), int64(-6); got != want {
			t.Errorf("~5 = %v, want %v", got, want)
		}
		if got, want := mustUnary(t, unary, "~", nil), int64(-1); got != want {
			t.Errorf("~null = %v, want %v", got, want)
		}
	})

	t.Run("negate", func(t *testing.T) {
		if got, want := mustUnary(t, unary, "-", int64(5)), int64(-5); got != want {
			t.Errorf("-5 = %v, want %v", got, want)
		}

		zero, ok := mustUnary(t, unary, "-", 0.0).(float64)
		if !ok {
			t.Fatalf("-0.0 answered %T, want a float64", mustUnary(t, unary, "-", 0.0))
		}
		if !math.Signbit(zero) {
			t.Error("-0.0 lost the sign of zero")
		}

		if got, want := mustUnary(t, unary, "-", int64(math.MinInt64)), -float64(math.MinInt64); got != want {
			t.Errorf("-MinInt64 = %#v, want %#v", got, want)
		}
	})
}

// mustUnary evaluates one unary operator, failing the test on an error.
func mustUnary(t *testing.T, unary func(*testing.T, string, any) (any, error), op string, value any) any {
	t.Helper()
	got, err := unary(t, op, value)
	if err != nil {
		t.Fatalf("%q %#v: %v", op, value, err)
	}
	return got
}
