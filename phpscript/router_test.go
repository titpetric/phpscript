package phpscript_test

import (
	nethttp "net/http"
	"testing"

	"github.com/titpetric/phpscript/phpscript"
)

// TestRouter covers the interface a router satisfies.
func TestRouter(t *testing.T) {
	t.Parallel()
	var router phpscript.Router = nethttp.NewServeMux()
	if router == nil {
		t.Fatal("a ServeMux did not satisfy Router")
	}
}
