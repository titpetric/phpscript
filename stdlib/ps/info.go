package ps

import (
	"github.com/titpetric/phpscript/runner"
)

// RegisterInfo installs phpinfo().
func RegisterInfo(rt *runner.Runtime) {
	// phpinfo prints a compact runtime report, the same one the phpscript `info` command shows.
	rt.RegisterFunc("phpinfo", func(_ ...any) (bool, error) {
		return true, rt.PHPInfo()
	})
}
