package bindings

import (
	"time"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("time"), func(rt *runner.Runtime) {
		gobind.For("time").
			// Runtime\Go\Time\Sleep pauses the script for $d, a duration or a string such as "100ms".
			Bind("Sleep", time.Sleep).
			// Runtime\Go\Time\Now returns the current local time.
			Bind("Now", time.Now).
			// Runtime\Go\Time\Parse reads $value under $layout.
			Bind("Parse", time.Parse).
			// Runtime\Go\Time\ParseDuration reads $s such as "100ms".
			Bind("ParseDuration", time.ParseDuration).
			Register(rt)
	})
}
