package bindings

import (
	"strconv"

	"github.com/titpetric/phpscript/internal/gobind"
	"github.com/titpetric/phpscript/runner"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("strconv"), func(rt *runner.Runtime) {
		gobind.For("strconv").
			// Runtime\Go\Strconv\Atoi parses $s as a base-10 integer.
			Bind("Atoi", strconv.Atoi).
			// Runtime\Go\Strconv\Itoa renders $i in base 10.
			Bind("Itoa", strconv.Itoa).
			Register(rt)
	})
}
