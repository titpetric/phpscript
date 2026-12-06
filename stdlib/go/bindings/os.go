package bindings

import (
	"os"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("os"), func(rt *runner.Runtime) {
		gobind.For("os").
			// Runtime\Go\Os\Getenv returns the value of environment variable $key, or "" for a name the process does not hold.
			Bind("Getenv", os.Getenv).
			// Runtime\Go\Os\Stderr is the process standard error stream.
			Bind("Stderr", os.Stderr).
			// Runtime\Go\Os\Stdout is the process standard output stream.
			Bind("Stdout", os.Stdout).
			// Runtime\Go\Os\Stdin is the process standard input stream.
			Bind("Stdin", os.Stdin).
			// Runtime\Go\Os\Interrupt is the process's interrupt signal, Ctrl-C.
			Bind("Interrupt", os.Interrupt).
			Register(rt)
	})
}
