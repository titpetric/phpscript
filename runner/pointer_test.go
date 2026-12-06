package runner_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
	rt "github.com/titpetric/phpscript/runner"
)

// TestPointer covers the value `&x` answers: the read a `*$p` makes, the write
// a `*$p = v` makes, and the two script forms.
func TestPointer(t *testing.T) {
	t.Parallel()

	t.Run("get", func(t *testing.T) {
		r := mustNew(t, nil, rt.Options{})
		scope := rt.NewScope()
		scope.Set("value", int64(7))

		value, err := r.Eval(&model.AddrOf{X: &model.Var{Name: "value"}}, scope)
		if err != nil {
			t.Fatalf("Eval: %v", err)
		}
		p, ok := value.(*rt.Pointer)
		if !ok {
			t.Fatalf("&value answered %T, want a pointer", value)
		}
		if got, err := p.Get(); err != nil || got != int64(7) {
			t.Fatalf("Get() = %#v, %v, want 7", got, err)
		}
	})

	t.Run("set", func(t *testing.T) {
		r := mustNew(t, nil, rt.Options{})
		scope := rt.NewScope()
		scope.Set("value", int64(1))

		value, err := r.Eval(&model.AddrOf{X: &model.Var{Name: "value"}}, scope)
		if err != nil {
			t.Fatalf("Eval: %v", err)
		}
		p := value.(*rt.Pointer)
		if err := p.Set(int64(2)); err != nil {
			t.Fatalf("Set: %v", err)
		}
		if got, _ := scope.Get("value"); got != int64(2) {
			t.Fatalf("the addressed value reads %#v, want 2", got)
		}
	})

	t.Run("operators", func(t *testing.T) {
		src := `<?php
$a = 1;
$p = &$a;
*$p = 2;
echo $a, "|", *$p, "\n";
$b = $a;
$b = 5;
echo $a, "|", $b, "\n";
$list = [1, 2];
$q = &$list[1];
*$q = 9;
*$q += 1;
echo $list[1], "|", *$q, "\n";
`
		prog, err := parser.ParseFileOptions("main.php", src, parser.Options{GoRuntime: true})
		if err != nil {
			t.Fatalf("parse: %v", err)
		}

		var out strings.Builder
		r := mustNew(t, &out, rt.Options{Runtime: rt.RuntimeGo})
		r.UpdateFilename("main.php")
		if err := r.Run(prog); err != nil {
			t.Fatalf("run: %v", err)
		}
		if got, want := out.String(), "2|2\n2|5\n10|10\n"; got != want {
			t.Fatalf("output = %q, want %q", got, want)
		}
	})

	t.Run("property", func(t *testing.T) {
		src := `<?php
class User {
	public $age = 1;
}
$u = new User;
$p = &$u->age;
*$p = 2;
echo $u->age, "|", *$p, "\n";
`
		prog, err := parser.ParseFileOptions("main.php", src, parser.Options{GoRuntime: true})
		if err != nil {
			t.Fatalf("parse: %v", err)
		}

		var out strings.Builder
		r := mustNew(t, &out, rt.Options{Runtime: rt.RuntimeGo})
		r.UpdateFilename("main.php")
		if err := r.Run(prog); err != nil {
			t.Fatalf("run: %v", err)
		}
		if got, want := out.String(), "2|2\n"; got != want {
			t.Fatalf("output = %q, want %q", got, want)
		}
	})
}
