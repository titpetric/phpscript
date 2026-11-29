package bindings

import (
	"time"

	"github.com/titpetric/phpscript/internal/gobind"
	"github.com/titpetric/phpscript/runner"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("time"), func(rt *runner.Runtime) {
		gobind.For("time").
			// Runtime\Go\Time\Sleep pauses the script for $d, a duration or a string such as "100ms".
			Bind("Sleep", time.Sleep).
			Register(rt)
	})
}
