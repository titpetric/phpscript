package bindings

import (
	"net"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("net"), func(rt *runner.Runtime) {
		gobind.For("net").
			// Runtime\Go\Net\Listen listens on the network $network at $address.
			Bind("Listen", net.Listen).
			Register(rt)
	})
}
