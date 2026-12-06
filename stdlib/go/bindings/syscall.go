package bindings

import (
	"syscall"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("syscall"), func(rt *runner.Runtime) {
		gobind.For("syscall").
			// Runtime\Go\Syscall\SIGINT is the interrupt signal, Ctrl-C.
			Bind("SIGINT", syscall.SIGINT).
			// Runtime\Go\Syscall\SIGTERM is the termination signal.
			Bind("SIGTERM", syscall.SIGTERM).
			Register(rt)
	})
}
