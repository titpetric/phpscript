package bindings

import (
	"database/sql"

	"github.com/titpetric/phpscript/internal/gobind"
	"github.com/titpetric/phpscript/runner"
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
