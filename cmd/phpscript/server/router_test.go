package server_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/runner"
)

func TestModuleMountRoutesEveryPathToTheSite(t *testing.T) {
	t.Parallel()
	module, err := pkg.NewModule(writeTree(t, fstest.MapFS{
		"public/index.php":        {Data: []byte(`<?php echo "home";`)},
		"public/assets/style.css": {Data: []byte(`body { color: red; }`)},
		"public/docs/index.html":  {Data: []byte(`<h1>docs</h1>`)},
	}), pkg.DefaultDocumentRoot, runner.Options{}, false, false)
	if err != nil {
		t.Fatal(err)
	}
	h := mount(t, module)
	for _, test := range []struct{ path, body string }{
		{path: "/", body: "home"},
		{path: "/assets/style.css", body: "body { color: red; }"},
		{path: "/docs/", body: "<h1>docs</h1>"},
	} {
		rr := fetch(h, http.MethodGet, test.path, nil)
		if rr.Code != http.StatusOK || rr.Body.String() != test.body {
			t.Errorf("GET %s = %d %q, want 200 %q", test.path, rr.Code, rr.Body.String(), test.body)
		}
	}
}
