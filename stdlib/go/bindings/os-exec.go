package bindings

import (
	"os/exec"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("os/exec"), func(rt *runner.Runtime) {
		gobind.For("os/exec").
			// Runtime\Go\Os\Exec\Command returns the command that runs $name with $arg, without a shell.
			Bind("Command", exec.Command).
			// Runtime\Go\Os\Exec\CommandContext returns the command that runs $name with $arg, killed when the request context ends.
			Bind("CommandContext", exec.CommandContext).
			// Runtime\Go\Os\Exec\LookPath returns the path of executable $file, or an error when no directory on PATH holds it.
			Bind("LookPath", exec.LookPath).
			// Runtime\Go\Os\Exec\ErrNotFound is the error LookPath answers for a file no directory on PATH holds.
			Bind("ErrNotFound", exec.ErrNotFound).
			// Runtime\Go\Os\Exec\ErrWaitDelay is the error a command answers when its output pipes stay open past WaitDelay.
			Bind("ErrWaitDelay", exec.ErrWaitDelay).
			Register(rt)
	})
}
