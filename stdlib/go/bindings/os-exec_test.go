package bindings_test

import (
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
)

// TestRegisterExec covers captured output and a missing executable.
func TestRegisterExec(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Os\Exec`, []gotest.Case{
		{
			Src:  `use Runtime\Go\Os\Exec; $c = Exec\Command("sh", "-c", "echo out"); echo $c->Output();`,
			Want: "out\n",
		},
		{
			Src:  `use Runtime\Go\Os\Exec; try { Exec\LookPath("no-such-exec-phpscript"); } catch (RuntimeException $e) { echo "refused"; }`,
			Want: "refused",
		},
	})
}
