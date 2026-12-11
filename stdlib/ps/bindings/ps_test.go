package bindings_test

import (
	"testing"

	_ "github.com/titpetric/phpscript/stdlib/ps/bindings"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps"
)

func TestInitRegistersEveryArea(t *testing.T) {
	t.Parallel()
	registered := map[string]bool{}
	for _, name := range runner.Namespaces() {
		registered[name] = true
	}
	for _, area := range ps.Areas {
		if !registered[area.Name] {
			t.Errorf("%s is not a registered namespace", area.Name)
		}
	}
	if got, want := len(runner.Bindings()), len(ps.Areas); got < want {
		t.Errorf("Bindings holds %d installers, want at least %d", got, want)
	}
}
