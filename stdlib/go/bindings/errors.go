package bindings

import (
	"errors"

	"github.com/titpetric/phpscript/internal/gobind"
	"github.com/titpetric/phpscript/runner"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("errors"), func(rt *runner.Runtime) {
		gobind.For("errors").
			// Runtime\Go\Errors\New returns the error holding $text, which the call raises.
			Bind("New", errors.New).
			Register(rt)
	})
}
