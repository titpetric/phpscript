package bindings

import (
	"io"

	"github.com/titpetric/phpscript/internal/gobind"
	"github.com/titpetric/phpscript/runner"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("io"), func(rt *runner.Runtime) {
		gobind.For("io").
			// Runtime\Go\IO\ReadAll reads $reader to the end and returns the bytes.
			Bind("ReadAll", io.ReadAll).
			// Runtime\Go\IO\ReadFull reads $buf full from $reader.
			Bind("ReadFull", io.ReadFull).
			Register(rt)
	})
}
