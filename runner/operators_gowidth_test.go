package runner_test

import (
	"errors"
	"math"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestGoWidthOperators covers arithmetic, bitwise and unary operators at a
// typed value's width. Two values of one width answer that width and wrap. A
// typed value with a php number answers the typed width. Two different widths
// answer a TypeError, as go refuses the pair outright.
func TestGoWidthOperators(t *testing.T) {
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

	t.Run("arithmetic", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			op   string
			a, b any
			want any
		}{
			{"signed addition wraps", "+", int8(100), int8(100), int8(-56)},
			{"a php number converts", "+", int8(100), int64(1), int8(101)},
			{"the left operand may be php's", "*", int64(2), int8(3), int8(6)},
			{"unsigned subtraction wraps", "-", uint8(0), int64(1), uint8(255)},
			{"unsigned at the widest", "-", uint64(0), int64(1), uint64(math.MaxUint64)},
			{"division truncates", "/", int8(7), int8(2), int8(3)},
			{"modulo keeps the width", "%", int8(7), int8(2), int8(1)},
			{"a float width computes in float", "/", float32(1), float32(3), float32(1) / float32(3)},
			{"the exponent wraps at the width", "**", int8(2), int8(10), int8(0)},
		} {
			got, err := binary(t, tc.op, tc.a, tc.b)
			if err != nil {
				t.Errorf("%s: %q: %v", tc.name, tc.op, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%s: %q = %#v, want %#v", tc.name, tc.op, got, tc.want)
			}
		}
	})

	t.Run("operands", func(t *testing.T) {
		if got, err := binary(t, "+", int64(1), 0.5); err != nil || got != 1.5 {
			t.Errorf("an expression over two php numbers = %#v, %v, want 1.5", got, err)
		}

		// A zero divisor raises the class php raises, at every width.
		for _, tc := range []struct {
			op      string
			a, b    any
			message string
		}{
			{"/", int8(7), int8(0), "Division by zero"},
			{"%", int8(7), int8(0), "Modulo by zero"},
			{"/", uint8(7), uint8(0), "Division by zero"},
			{"%", uint8(7), uint8(0), "Modulo by zero"},
			{"/", float32(7), float32(0), "Division by zero"},
			{"%", float32(7), float32(0), "Modulo by zero"},
		} {
			_, err := binary(t, tc.op, tc.a, tc.b)
			var zero *rt.DivisionByZeroError
			if !errors.As(err, &zero) {
				t.Errorf("%q by zero = %v, want a DivisionByZeroError", tc.op, err)
				continue
			}
			if zero.Message != tc.message {
				t.Errorf("%q by zero says %q, want %q", tc.op, zero.Message, tc.message)
			}
		}

		_, err := binary(t, "+", int8(1), int16(1))
		var operand *rt.OperandError
		if !errors.As(err, &operand) {
			t.Fatalf("int8 + int16 = %v, want an OperandError", err)
		}
		if want := "Unsupported operand types: int8 + int16"; operand.Message != want {
			t.Errorf("the message is %q, want %q", operand.Message, want)
		}
	})

	t.Run("bitwise", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			op   string
			a, b any
			want any
		}{
			{"and", "&", uint8(12), uint8(10), uint8(8)},
			{"or", "|", uint8(12), uint8(10), uint8(14)},
			{"xor", "^", uint8(12), uint8(10), uint8(6)},
			{"a shift out of the width", "<<", int32(1), int64(31), int32(math.MinInt32)},
			{"a shift past the width", "<<", int8(1), int64(64), int8(0)},
			{"an unsigned shift reads zeroes in", ">>", uint8(255), int64(4), uint8(15)},
			{"a signed shift keeps the sign", ">>", int8(-8), int64(1), int8(-4)},
			{"a signed shift past the width", ">>", int8(-8), int64(64), int8(-1)},
		} {
			got, err := binary(t, tc.op, tc.a, tc.b)
			if err != nil {
				t.Errorf("%s: %q: %v", tc.name, tc.op, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%s: %q = %#v, want %#v", tc.name, tc.op, got, tc.want)
			}
		}

		if _, err := binary(t, "<<", int8(1), int64(-1)); err == nil {
			t.Error("a shift by a negative count raised nothing")
		}
		if _, err := binary(t, "&", float32(1), float32(1)); err == nil {
			t.Error("bitwise read bits off a float width without an error")
		}
	})

	t.Run("unary", func(t *testing.T) {
		for _, tc := range []struct {
			value any
			op    string
			want  any
		}{
			{int8(-128), "-", int8(-128)},
			{int8(5), "-", int8(-5)},
			{uint8(1), "-", uint8(255)},
			{float32(0.5), "-", float32(-0.5)},
			{uint8(0), "~", uint8(255)},
		} {
			got, err := unary(t, tc.op, tc.value)
			if err != nil {
				t.Errorf("%q %#v: %v", tc.op, tc.value, err)
				continue
			}
			if got != tc.want {
				t.Errorf("%q %#v = %#v, want %#v", tc.op, tc.value, got, tc.want)
			}
		}

		if got, err := unary(t, "-", int64(1)); err != nil || got != int64(-1) {
			t.Errorf("-int64(1) = %#v, %v, want -1", got, err)
		}
	})
}
