package runner_test

import (
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
)

// TestRuntime_HandlerFunc covers the conversion: the callable answers with the
// writer and request it was given, on a worker fork.
func TestRuntime_HandlerFunc(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})

	program, err := parser.Parse(`<?php function answer($w, $r) { echo "ok ", $r->URL->Path; }`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("Run: %v", err)
	}
	callable, err := rt.AsCallable("answer")
	if err != nil {
		t.Fatalf("AsCallable: %v", err)
	}

	response := httptest.NewRecorder()
	rt.HandlerFunc(callable)(response, httptest.NewRequest(nethttp.MethodGet, "/greet", nil))
	if got := response.Body.String(); got != "ok /greet" {
		t.Errorf("body = %q, want %q", got, "ok /greet")
	}
}

// TestRuntime_HandlerFuncConcurrent covers the pool: every request runs on a
// fork, and a response reaches its own writer.
func TestRuntime_HandlerFuncConcurrent(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})

	program, err := parser.Parse(`<?php function answer($w, $r) { echo $r->URL->Path; }`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("Run: %v", err)
	}
	callable, err := rt.AsCallable("answer")
	if err != nil {
		t.Fatalf("AsCallable: %v", err)
	}
	handler := rt.HandlerFunc(callable)

	var wg sync.WaitGroup
	for i := range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := "/row/" + string(rune('a'+i%26))
			response := httptest.NewRecorder()
			handler(response, httptest.NewRequest(nethttp.MethodGet, path, nil))
			if got := response.Body.String(); got != path {
				t.Errorf("body = %q, want %q", got, path)
			}
		}()
	}
	wg.Wait()
}
