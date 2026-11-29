package bindings_test

import (
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
)

// TestRegisterTime covers a string duration, the spelling a script writes.
func TestRegisterTime(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Time`, []gotest.Case{
		{Src: `use Runtime\Go\Time; Time\Sleep("1ms"); echo "awake";`, Want: "awake"},
	})
}
