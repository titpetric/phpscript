package runner_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func TestBitwiseSemantics(t *testing.T) {
	t.Parallel()
	tests := []struct {
		expr string
		want string
	}{
		{`"12abc" & 3`, "0"},
		{`"12abc" | 3`, "15"},
		{`true | 0`, "1"},
		{`false | 0`, "0"},
		{`1.9 & 3`, "1"},
		{`-1.9 | 0`, "-1"},
		{`null | 5`, "5"},
		{`null & 5`, "0"},
		{`"3" & 1`, "1"},

		{`"3" & "1"`, "1"},
		{`"a" | "b"`, "c"},
		{`"abc" & "ab"`, "ab"},
		{`"abc" | "ab"`, "abc"},
		{`strlen("abc" ^ "ab")`, "2"},
		{`"Hello" ^ "    "`, "hELL"},

		{`~5`, "-6"},
		{`~-6`, "5"},
		{`~0`, "-1"},
		{`~1.9`, "-2"},
		{`~ ~"abc"`, "abc"},
		{`strlen(~"abc")`, "3"},

		{`1 << 63`, "-9223372036854775808"},
		{`1 << 64`, "0"},
		{`-1 >> 63`, "-1"},
		{`-1 >> 64`, "-1"},
		{`5 >> 70`, "0"},
		{`PHP_INT_MAX << 1`, "-2"},
		{`-8 >> 1`, "-4"},
	}

	for _, test := range tests {
		t.Run(test.expr, func(t *testing.T) {
			if got := evalPHP(t, "<?php echo "+test.expr+";"); got != test.want {
				t.Errorf("%s = %q, want %q", test.expr, got, test.want)
			}
		})
	}
}

func TestBitwiseNegativeShiftIsCatchable(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		`<?php try { echo 1 << -1; } catch (ArithmeticError $e) { echo get_class($e), ":", $e->getMessage(); }`,
		`<?php $x = 1; try { $x >>= -1; } catch (ArithmeticError $e) { echo get_class($e), ":", $e->getMessage(); }`,
	} {
		want := "ArithmeticError:Bit shift by negative number"
		if got := evalPHP(t, src); got != want {
			t.Errorf("%s\n  = %q, want %q", src, got, want)
		}
	}
}

func evalPHP(t *testing.T, src string) string {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run %q: %v", src, err)
	}
	return out.String()
}
