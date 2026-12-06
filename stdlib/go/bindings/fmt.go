package bindings

import (
	"fmt"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("fmt"), func(rt *runner.Runtime) {
		gobind.For("fmt").
			// Runtime\Go\Fmt\Sprintf formats $args under $format and returns the string.
			Bind("Sprintf", fmt.Sprintf).
			// Runtime\Go\Fmt\Sprint concatenates $args, with spaces between neighbours that are both not strings.
			Bind("Sprint", fmt.Sprint).
			// Runtime\Go\Fmt\Sprintln concatenates $args with spaces between neighbours, plus a newline behind.
			Bind("Sprintln", fmt.Sprintln).
			// Runtime\Go\Fmt\Fprintf writes $args under $format to $w, a writer the script names.
			Bind("Fprintf", fmt.Fprintf).
			// Runtime\Go\Fmt\Errorf returns the formatted error, which the call raises.
			Bind("Errorf", fmt.Errorf).
			Register(rt)
	})
}
