package runner_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestIdent covers the slot spelling of a PHP name. `$this` keeps the bare
// name and a variable maps to one slot; a bare constant of the same spelling
// maps to another, so a variable and a constant share no storage.
func TestIdent(t *testing.T) {
	t.Parallel()
	r := mustNew(t, nil, rt.Options{})

	read := func(t *testing.T, name string, constant bool) (any, error) {
		t.Helper()
		return r.Eval(&model.Var{Name: name, Const: constant}, scopeWith(name, "variable"))
	}

	t.Run("variable", func(t *testing.T) {
		for _, name := range []string{"x", "rows", "this"} {
			got, err := read(t, name, false)
			if err != nil {
				t.Fatalf("$%s: %v", name, err)
			}
			if got != "variable" {
				t.Errorf("$%s = %#v, want the variable", name, got)
			}
		}
	})

	t.Run("constant", func(t *testing.T) {
		r.SetConst("PHP_EOL", "\n")
		got, err := r.Eval(&model.Var{Name: "PHP_EOL", Const: true}, rt.NewScope())
		if err != nil {
			t.Fatalf("const: %v", err)
		}
		if got != "\n" {
			t.Errorf("PHP_EOL = %#v, want the constant", got)
		}

		r.SetConst("x", "constant")
		got, err = r.Eval(&model.Var{Name: "x", Const: true}, rt.NewScope())
		if err != nil {
			t.Fatalf("x constant: %v", err)
		}
		if got != "constant" {
			t.Errorf("x constant = %#v, want the constant", got)
		}
	})
}

// scopeWith returns a scope holding name under the variable slot.
func scopeWith(name, value string) *rt.Scope {
	scope := rt.NewScope()
	scope.Set(name, value)
	return scope
}
