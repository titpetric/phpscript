package server_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
)

func TestCoveragePath(t *testing.T) {
	t.Parallel()
	if pkg.CoveragePath != "/debug/phpscript/coverage" {
		t.Fatalf("CoveragePath = %q, want /debug/phpscript/coverage", pkg.CoveragePath)
	}
}

func TestDefaultHandlerDoesNotServeTheCoverageEndpoint(t *testing.T) {
	t.Parallel()
	h, err := pkg.NewHandler(fstest.MapFS{
		"public/index.php": {Data: []byte(`<?php echo "home";`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	rr := fetch(h, http.MethodGet, pkg.CoveragePath, nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}
}
