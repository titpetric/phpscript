package bindings_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
	"github.com/titpetric/phpscript/runner"
)

// TestRegisterIO covers the response body a script reads.
func TestRegisterIO(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "hello")
	}))
	defer server.Close()

	const header = `use Runtime\Go; import "net/http"; import "io"; `
	gotest.Run(t, `Runtime\Go\IO`, []gotest.Case{
		{
			Src:  header + fmt.Sprintf(`$r = http.Get(%q); echo $r->StatusCode, io.ReadAll($r->Body);`, server.URL),
			Want: "200hello",
		},
		{Src: `echo function_exists('Runtime\Go\IO\ReadAll') ? "carried" : "absent";`, Want: "absent"},
	})
}

// TestIONamespace pins the registration an import resolves to.
func TestIONamespace(t *testing.T) {
	if _, ok := runner.NamespaceInstaller(`Runtime\Go\IO`); !ok {
		t.Error("the area is not registered")
	}
}
