package phpscript_test

import (
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/phpscript"
	"github.com/titpetric/phpscript/runner"
)

// TestBind covers the host API: a PHP function mounts on a router and answers
// the request it is given.
func TestBind(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})

	program, err := parser.Parse(`<?php function answer($w, $r) { echo $r->URL->Path; }`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("Run: %v", err)
	}

	mux := nethttp.NewServeMux()
	if err := phpscript.Bind(mux, rt, "GET /greet", "answer"); err != nil {
		t.Fatalf("Bind: %v", err)
	}

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/greet", nil))
	if got := response.Body.String(); got != "/greet" {
		t.Errorf("body = %q, want %q", got, "/greet")
	}
}
