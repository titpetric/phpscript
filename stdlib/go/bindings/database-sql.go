// Package bindings holds one go area per file, installed from init().
//
// See docs/reference/extensions/go-imports.md.
package bindings

import (
	"database/sql"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("database/sql"), func(rt *runner.Runtime) {
		gobind.For("database/sql").
			// Runtime\Go\Database\SQL\Open opens $driver with $dsn.
			Bind("Open", sql.Open).
			// Runtime\Go\Database\SQL\ErrNoRows is the error Scan reports for a query that matched no row.
			Bind("ErrNoRows", sql.ErrNoRows).
			Register(rt)
	})
}
