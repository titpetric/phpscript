package bindings_test

import (
	"testing"

	_ "modernc.org/sqlite"

	"github.com/titpetric/phpscript/internal/gotest"
)

// TestRegisterSQL covers the host connection and an unknown name.
func TestRegisterSQL(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Database\SQL`, []gotest.Case{
		{Src: `use Runtime\Go\Database\SQL; $db = SQL\Open("sqlite", "file:go_sql_test?mode=memory&cache=shared"); $db->Close(); echo "opened";`, Want: "opened"},
		{Src: `use Runtime\Go\Database\SQL; try { SQL\Open("nope", "x"); } catch (error $e) { echo "refused"; }`, Want: "refused"},
		{Src: `echo function_exists('Runtime\Go\Database\SQL\Open') ? "installed" : "none";`, Want: "none"},
	})
}
