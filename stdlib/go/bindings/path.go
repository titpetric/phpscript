package bindings

import (
	"path"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("path"), func(rt *runner.Runtime) {
		gobind.For("path").
			// Runtime\Go\Path\Base returns the last element of $p.
			Bind("Base", path.Base).
			// Runtime\Go\Path\Dir returns all but the last element of $p.
			Bind("Dir", path.Dir).
			// Runtime\Go\Path\Ext returns the file name extension of $p, with its dot.
			Bind("Ext", path.Ext).
			// Runtime\Go\Path\Clean returns the shortest spelling of $p, lexically.
			Bind("Clean", path.Clean).
			// Runtime\Go\Path\IsAbs reports whether $p is absolute.
			Bind("IsAbs", path.IsAbs).
			// Runtime\Go\Path\Join joins the elements into one cleaned path.
			Bind("Join", path.Join).
			// Runtime\Go\Path\Match reports whether $name matches the shell pattern.
			Bind("Match", path.Match).
			Register(rt)
	})
}
