package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestDelta(t *testing.T) {
	t.Parallel()
	d := mustNew(t, nil, rt.Options{}).Track(func(*rt.Runtime) {})
	if len(d.Funcs)+len(d.Replaced)+len(d.Classes)+len(d.Constants) != 0 {
		t.Fatalf("got %+v", d)
	}
}
