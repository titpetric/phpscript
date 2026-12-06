package expr_test

import (
	"fmt"
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner/expr"
)

// TestDirectCompileOperators covers the operator and interpolation
// sub-compilers. An arithmetic operator resolves through the Arith helper,
// `&&` and `||` short-circuit, unary `+` is the numeric cast 0 + $x through
// Arith, and the interpolation parts write to one builder. An operator
// outside a table is a compile error.
func TestDirectCompileOperators(t *testing.T) {
	t.Parallel()

	t.Run("binary", func(t *testing.T) {
		helpers := &expr.Helpers{
			Truthy: func(v any) bool { return v == true },
			Arith: func(op string, a, b any) (any, error) {
				if op != "+" {
					t.Errorf("Arith saw op %q, want +", op)
				}
				return a.(int64) + b.(int64), nil
			},
		}

		sum := &model.Binary{Op: "+", Left: &model.Lit{Value: int64(2)}, Right: &model.Lit{Value: int64(3)}}
		compiled, err := expr.CompileExpr(sum, helpers)
		if err != nil {
			t.Fatalf("CompileExpr: %v", err)
		}
		value, err := expr.Run(compiled.Program, &expr.Env{})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if value != int64(5) {
			t.Errorf("Run() = %#v, want 5", value)
		}

		// The right operand is a call into the base env and evaluating it without
		// a base entry errors: a short-circuited `&&` never reaches it.
		decided := &model.Binary{
			Op:    "&&",
			Left:  &model.Lit{Value: false},
			Right: &model.Call{Name: "boom"},
		}
		compiled, err = expr.CompileExpr(decided, helpers)
		if err != nil {
			t.Fatalf("CompileExpr: %v", err)
		}
		value, err = expr.Run(compiled.Program, &expr.Env{})
		if err != nil {
			t.Fatalf("a short-circuited && evaluated its right operand: %v", err)
		}
		if value != false {
			t.Errorf("Run() = %#v, want false", value)
		}

		if _, err := expr.CompileExpr(&model.Binary{Op: "??", Left: sum, Right: sum}, helpers); err == nil {
			t.Error("an unsupported binary operator compiled")
		}
	})

	// `!` reads the Truthy helper, `-` the Negate helper, unary `+` is the
	// numeric cast 0 + $x through Arith, and an operator outside the table is a
	// compile error.
	t.Run("unary", func(t *testing.T) {
		helpers := &expr.Helpers{
			Truthy: func(v any) bool { return v == true },
			Negate: func(v any) any { return -v.(int64) },
			Arith: func(op string, a, b any) (any, error) {
				return a.(int64) + b.(int64), nil
			},
		}

		for _, tc := range []struct {
			op    string
			value any
			want  any
		}{
			{"!", true, false},
			{"-", int64(5), int64(-5)},
			{"+", int64(7), int64(7)},
		} {
			compiled, err := expr.CompileExpr(&model.Unary{Op: tc.op, X: &model.Lit{Value: tc.value}}, helpers)
			if err != nil {
				t.Fatalf("CompileExpr(%q): %v", tc.op, err)
			}
			got, err := expr.Run(compiled.Program, &expr.Env{})
			if err != nil {
				t.Fatalf("Run(%q): %v", tc.op, err)
			}
			if got != tc.want {
				t.Errorf("Run(%q) = %#v, want %#v", tc.op, got, tc.want)
			}
		}

		if _, err := expr.CompileExpr(&model.Unary{Op: "?", X: &model.Lit{Value: int64(1)}}, helpers); err == nil {
			t.Error("an unsupported unary operator compiled")
		}
	})

	// The parts write to one builder and the result allocates once. A lone
	// literal part is the whole result. A literal without parts is the empty
	// string.
	t.Run("interpolation", func(t *testing.T) {
		helpers := &expr.Helpers{
			Str: func(v any) string { return fmt.Sprint(v) },
		}

		interp := &model.Interp{Parts: []model.Expr{
			&model.Lit{Value: "n="},
			&model.Var{Name: "n"},
		}}
		compiled, err := expr.CompileExpr(interp, helpers)
		if err != nil {
			t.Fatalf("CompileExpr: %v", err)
		}
		env := &expr.Env{Vars: make([]any, compiled.Program.NumSlots())}
		env.Vars[compiled.Vars[0].Slot] = int64(7)
		value, err := expr.Run(compiled.Program, env)
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		if value != "n=7" {
			t.Errorf("Run() = %#v, want %q", value, "n=7")
		}

		lone, err := expr.CompileExpr(&model.Interp{Parts: []model.Expr{&model.Lit{Value: "text"}}}, helpers)
		if err != nil {
			t.Fatalf("CompileExpr: %v", err)
		}
		if value, _ := expr.Run(lone.Program, &expr.Env{}); value != "text" {
			t.Errorf("a lone literal part evaluated to %#v, want itself", value)
		}

		empty, err := expr.CompileExpr(&model.Interp{}, helpers)
		if err != nil {
			t.Fatalf("CompileExpr: %v", err)
		}
		if value, _ := expr.Run(empty.Program, &expr.Env{}); value != "" {
			t.Errorf("an empty literal evaluated to %#v, want the empty string", value)
		}
	})
}
