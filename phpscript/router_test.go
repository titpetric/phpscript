package phpscript_test

import (
	nethttp "net/http"
	"testing"

	"github.com/titpetric/phpscript/phpscript"
)

func TestRouter(t *testing.T) {
	t.Parallel()
	var router phpscript.Router = nethttp.NewServeMux()
	if router == nil {
		t.Fatal("a ServeMux did not satisfy Router")
	}
}
