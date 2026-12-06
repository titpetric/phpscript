package bindings

import (
	"io"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("io"), func(rt *runner.Runtime) {
		gobind.For("io").
			// Runtime\Go\IO\ReadAll reads $reader to the end and returns the bytes.
			Bind("ReadAll", io.ReadAll).
			// Runtime\Go\IO\ReadFull reads $buf full from $reader.
			Bind("ReadFull", io.ReadFull).
			// Runtime\Go\IO\Copy writes $reader to $writer until the end.
			Bind("Copy", io.Copy).
			// Runtime\Go\IO\WriteString writes $s to $writer.
			Bind("WriteString", io.WriteString).
			Register(rt)
	})
}
