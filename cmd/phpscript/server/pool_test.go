package server_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/runner"
)

var poolFS = fstest.MapFS{
	"public/state.php":   {Data: []byte(`<?php function next() { static $n = 0; $n = $n + 1; return $n; } echo next();`)},
	"public/globals.php": {Data: []byte(`<?php echo $x ?? "unset"; $x = 1;`)},
}

func TestPoolServesEachRequestFromAFreshSession(t *testing.T) {
	t.Parallel()
	for _, flatstack := range []bool{false, true} {
		flatstack := flatstack
		t.Run(flatstackName(flatstack), func(t *testing.T) {
			t.Parallel()
			module, err := pkg.NewModule(writeTree(t, poolFS), pkg.DefaultDocumentRoot, runner.Options{}, flatstack, false)
			if err != nil {
				t.Fatal(err)
			}
			h := mount(t, module)
			for i := 0; i < 2; i++ {
				rr := fetch(h, http.MethodGet, "/state.php", nil)
				if rr.Code != http.StatusOK || rr.Body.String() != "1" {
					t.Fatalf("request %d: status = %d, body = %q, want 1", i, rr.Code, rr.Body.String())
				}
				rr = fetch(h, http.MethodGet, "/globals.php", nil)
				if rr.Code != http.StatusOK || rr.Body.String() != "unset" {
					t.Fatalf("request %d: status = %d, body = %q, want unset", i, rr.Code, rr.Body.String())
				}
			}
		})
	}
}

func flatstackName(flatstack bool) string {
	if flatstack {
		return "flatstack"
	}
	return "interpreter"
}
