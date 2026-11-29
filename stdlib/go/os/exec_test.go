package os_test

import (
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
)

// TestExec covers a command that writes both streams and exits non-zero: the
// status is a result, not an error, so the script reads the streams.
func TestExec(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Os`, []gotest.Case{
		{
			Src:  `use Runtime\Go\Os; $r = Os\Exec("sh", "-c", "echo out; echo err >&2; exit 3"); echo $r["stdout"], $r["stderr"], $r["code"];`,
			Want: "out\nerr\n3",
		},
		{
			Src:  `use Runtime\Go\Os; $r = Os\Exec("sh", "-c", "exit 0"); echo "[", $r["stdout"], "]", $r["code"];`,
			Want: "[]0",
		},
	})
}
