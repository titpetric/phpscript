package parser_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
)

func shape(e model.Expr) string {
	switch n := e.(type) {
	case *model.Binary:
		return "(" + shape(n.Left) + " " + n.Op + " " + shape(n.Right) + ")"
	case *model.Unary:
		if n.Postfix {
			return "(" + shape(n.X) + n.Op + ")"
		}
		return "(" + n.Op + shape(n.X) + ")"
	case *model.Coalesce:
		return "(" + shape(n.Left) + " ?? " + shape(n.Right) + ")"
	case *model.Ternary:
		return "(" + shape(n.Cond) + " ? " + shape(n.Then) + " : " + shape(n.Else) + ")"
	case *model.Parenthesized:
		return shape(n.X)
	case *model.AssignExpr:
		return "(" + shape(n.Target) + " " + n.Op + " " + shape(n.Value) + ")"
	case *model.Var:
		if n.Const {
			return n.Name
		}
		return "$" + n.Name
	case *model.Lit:
		if text, ok := n.Value.(string); ok {
			return strconv.Quote(text)
		}
		return fmt.Sprintf("%v", n.Value)
	}
	return fmt.Sprintf("%T", e)
}

func expression(t *testing.T, src string) model.Expr {
	t.Helper()
	program := mustParse(t, "<?php echo "+src+";")
	echo, ok := program.Stmts[0].(*model.Echo)
	if !ok || len(echo.Args) != 1 {
		t.Fatalf("%q did not parse as one echo argument: %#v", src, program.Stmts[0])
	}
	return echo.Args[0]
}

func TestPrecedence(t *testing.T) {
	t.Parallel()

	t.Run("binary", func(t *testing.T) {
		for _, test := range []struct {
			src  string
			want string
		}{
			{src: `1 | 2 == 2`, want: `(1 | (2 == 2))`},
			{src: `1 << 2 + 3`, want: `(1 << (2 + 3))`},
			{src: `1 . 2 << 1`, want: `(1 . (2 << 1))`},
			{src: `2 + 3 . "x"`, want: `((2 + 3) . "x")`},
			{src: `1 + 2 * 3`, want: `(1 + (2 * 3))`},
			{src: `7 % 4 * 2`, want: `((7 % 4) * 2)`},
			{src: `10 - 2 - 3`, want: `((10 - 2) - 3)`},
			{src: `1 < 2 == true`, want: `((1 < 2) == true)`},
			{src: `true || false && false`, want: `(true || (false && false))`},
			{src: `1 & 2 ^ 3 | 4`, want: `(((1 & 2) ^ 3) | 4)`},
			{src: `$a === $b !== $c`, want: `(($a === $b) !== $c)`},
		} {
			if got := shape(expression(t, test.src)); got != test.want {
				t.Errorf("%s parsed as %s, want %s", test.src, got, test.want)
			}
		}
	})

	t.Run("coalesce and word operators", func(t *testing.T) {
		for _, test := range []struct {
			src  string
			want string
		}{
			{src: `$a ?? $b ?? $c`, want: `($a ?? ($b ?? $c))`},
			{src: `$a || $b ?? $c`, want: `(($a || $b) ?? $c)`},
			{src: `$a ?? $b ? 1 : 2`, want: `(($a ?? $b) ? 1 : 2)`},
			{src: `$a ?? $b = 1`, want: `($a ?? ($b = 1))`},
			{src: `$a ?? $b ??= 1`, want: `($a ?? ($b = ($b ?? 1)))`},
			{src: `true && $x ??= 5`, want: `(true && ($x = ($x ?? 5)))`},
			{src: `1 + 1 <=> 2`, want: `((1 + 1) <=> 2)`},
			{src: `1 <=> 2 + 3`, want: `(1 <=> (2 + 3))`},
			{src: `$a = 1 and 0`, want: `(($a = 1) and 0)`},
			{src: `$a or $b and $c`, want: `($a or ($b and $c))`},
			{src: `$a xor $b or $c`, want: `(($a xor $b) or $c)`},
			{src: `$a or $b xor $c and $d`, want: `($a or ($b xor ($c and $d)))`},
			{src: `$a AND $b`, want: `($a and $b)`},
		} {
			if got := shape(expression(t, test.src)); got != test.want {
				t.Errorf("%s parsed as %s, want %s", test.src, got, test.want)
			}
		}
	})

	t.Run("parentheses", func(t *testing.T) {
		e := expression(t, `(1 + 2) * 3`)
		if got, want := shape(e), `((1 + 2) * 3)`; got != want {
			t.Errorf("parsed as %s, want %s", got, want)
		}

		binary, ok := e.(*model.Binary)
		if !ok {
			t.Fatalf("got %T, want *model.Binary", e)
		}
		if _, ok := binary.Left.(*model.Parenthesized); !ok {
			t.Errorf("the left side is %T, want the group kept for the formatter", binary.Left)
		}
	})

	t.Run("ternary", func(t *testing.T) {
		if got, want := shape(expression(t, `$a > 1 ? "y" : "n"`)), `(($a > 1) ? "y" : "n")`; got != want {
			t.Errorf("parsed as %s, want %s", got, want)
		}
	})

	t.Run("assignment", func(t *testing.T) {
		if got, want := shape(expression(t, `$a = $b = 1`)), `($a = ($b = 1))`; got != want {
			t.Errorf("parsed as %s, want %s", got, want)
		}

		program := mustParse(t, `<?php echo 1;`)
		if _, ok := program.Stmts[0].(*model.Echo).Args[0].(*model.AssignExpr); ok {
			t.Error("a literal parsed as an assignment target")
		}
	})
}

func TestCoalesceAssignLowersToAssignment(t *testing.T) {
	t.Parallel()
	if _, err := parser.Parse("<?php $a[] ??= 5;"); err == nil {
		t.Error("an append target of ??= parsed; php cannot read one")
	}
	for _, src := range []string{`<?php $a['k'] ??= 5;`, `<?php $a[k()] ??= 5;`, `<?php f()->p ??= 5;`} {
		program := mustParse(t, src)
		assign, ok := program.Stmts[0].(*model.Assign)
		if !ok || assign.Op != "=" {
			t.Fatalf("%s: got %#v, want an assignment with op =", src, program.Stmts[0])
		}
		co, ok := assign.Value.(*model.Coalesce)
		if !ok || !co.Assign {
			t.Fatalf("%s: value is %#v, want a Coalesce marked Assign", src, assign.Value)
		}
	}
}
