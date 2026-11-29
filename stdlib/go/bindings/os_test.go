package bindings_test

import (
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
)

// TestRegisterOS covers Getenv for a held name and for a missing one.
func TestRegisterOS(t *testing.T) {
	t.Setenv("PHPSCRIPT_GO_OS", "value")
	gotest.Run(t, `Runtime\Go\Os`, []gotest.Case{
		{Src: `use Runtime\Go\Os; echo Os\Getenv("PHPSCRIPT_GO_OS");`, Want: "value"},
		{Src: `use Runtime\Go\Os; echo "[" . Os\Getenv("PHPSCRIPT_GO_OS_MISSING") . "]";`, Want: "[]"},
	})
}
