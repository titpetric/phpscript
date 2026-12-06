package stdlib_test

import (
	"testing"

	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib"
)

// TestOwned covers the first area to define a name owning it. Tables are per
// kind. A name two areas define belongs to the area that installs first.
func TestOwned(t *testing.T) {
	owned := pkg.Owners([]pkg.AreaInfo{
		{Name: `Runtime\PS\A`, Delta: runner.Delta{Funcs: []string{"f"}, Classes: []string{"C"}, Constants: []string{"K"}}},
		{Name: `Runtime\PX\B`, Delta: runner.Delta{Funcs: []string{"f", "g"}}},
	})
	if owned.Funcs["f"] != `Runtime\PS\A` || owned.Funcs["g"] != `Runtime\PX\B` {
		t.Errorf("functions owned wrongly: %v", owned.Funcs)
	}
	if owned.Classes["C"] != `Runtime\PS\A` || owned.Constants["K"] != `Runtime\PS\A` {
		t.Errorf("a class or constant owned wrongly: %v %v", owned.Classes, owned.Constants)
	}
}
