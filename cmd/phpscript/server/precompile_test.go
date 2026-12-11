package server_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/runner"
)

func TestPrecompileSiteServesItsTree(t *testing.T) {
	t.Parallel()
	for _, flatstack := range []bool{false, true} {
		flatstack := flatstack
		t.Run(flatstackName(flatstack), func(t *testing.T) {
			t.Parallel()
			module, err := pkg.NewModule(writeTree(t, fstest.MapFS{
				"public/index.php": {Data: []byte(`<?php echo "precompiled";`)},
				"lib.php":          {Data: []byte(`<?php function answer() { return 42; }`)},
				"public/use.php":   {Data: []byte(`<?php include "lib.php"; echo answer();`)},
			}), pkg.DefaultDocumentRoot, runner.Options{Precompile: true}, flatstack, false)
			if err != nil {
				t.Fatal(err)
			}
			h := mount(t, module)
			for _, test := range []struct{ path, body string }{
				{path: "/", body: "precompiled"},
				{path: "/use.php", body: "42"},
			} {
				rr := fetch(h, http.MethodGet, test.path, nil)
				if rr.Code != http.StatusOK || rr.Body.String() != test.body {
					t.Fatalf("GET %s = %d %q, want 200 %q", test.path, rr.Code, rr.Body.String(), test.body)
				}
			}
		})
	}
}
