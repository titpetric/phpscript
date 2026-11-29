package bindings_test

import (
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
)

// TestRegisterJSON covers Valid and Marshal over a go value.
func TestRegisterJSON(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Encoding\JSON`, []gotest.Case{
		{Src: `use Runtime\Go\Encoding\JSON; var_dump(JSON\Valid('{"a":1}'), JSON\Valid('{'));`, Want: "bool(true)\nbool(false)\n"},
		{Src: `use Runtime\Go\Encoding\JSON; echo JSON\Marshal(42);`, Want: "42"},
		{Src: `echo function_exists('json_encode') ? "global" : "none";`, Want: "global"},
	})
}
