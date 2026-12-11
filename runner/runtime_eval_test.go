package runner_test

import (
	"io"
	"slices"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestScopeBuiltins(t *testing.T) {
	t.Parallel()
	builtins := rt.ScopeBuiltins()
	if len(builtins) == 0 {
		t.Fatal("ScopeBuiltins answered nothing")
	}
	if !slices.Contains(builtins, "func_get_args") {
		t.Errorf("ScopeBuiltins = %v, want func_get_args among them", builtins)
	}

	r := mustNew(t, io.Discard, rt.Options{})
	for _, name := range builtins {
		if _, ok := r.LookupFunc(name); ok {
			t.Errorf("%s is in the function table, so it needs no listing", name)
		}
	}
}
