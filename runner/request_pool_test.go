package runner_test

import (
	"net/http/httptest"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestRequestPool(t *testing.T) {
	t.Parallel()
	pool := rt.NewRequestPool(2)
	request := httptest.NewRequest("GET", "/search?q=hi", nil)
	first := pool.Acquire(request, rt.Options{})
	if got := first.GetMap()["q"]; got != "hi" {
		t.Fatalf("q = %q, want hi", got)
	}
	pool.Release(first)

	second := pool.Acquire(request, rt.Options{})
	if got := second.GetMap()["q"]; got != "hi" {
		t.Fatalf("q after release = %q, want hi", got)
	}
	pool.Release(second)
}

func TestNewRequestPool(t *testing.T) {
	t.Parallel()
	pool := rt.NewRequestPool(0)
	if pool == nil {
		t.Fatal("NewRequestPool returned nil")
	}
	request := httptest.NewRequest("GET", "/search?q=hi", nil)
	ctx := pool.Acquire(request, rt.Options{})
	pool.Release(ctx)
}

func TestRequestPool_Acquire(t *testing.T) {
	t.Parallel()
	pool := rt.NewRequestPool(1)
	first := pool.Acquire(httptest.NewRequest("GET", "/first?q=one&old=1", nil), rt.Options{})
	if first.GetMap()["q"] != "one" || first.GetMap()["old"] != "1" {
		t.Fatalf("first GetMap = %v, want the first query", first.GetMap())
	}
	pool.Release(first)

	second := pool.Acquire(httptest.NewRequest("GET", "/second?q=two", nil), rt.Options{})
	if got := second.GetMap()["q"]; got != "two" {
		t.Errorf("q = %q, want two", got)
	}
	if _, ok := second.GetMap()["old"]; ok {
		t.Error("the second request carries a key from the first")
	}
	if got := second.Server["REQUEST_SCHEME"]; got != "http" {
		t.Errorf("REQUEST_SCHEME = %q, want the new request's server variables", got)
	}
	pool.Release(second)
}

func TestRequestPool_Release(t *testing.T) {
	t.Parallel()
	pool := rt.NewRequestPool(1)
	ctx := pool.Acquire(httptest.NewRequest("GET", "/first?q=one", nil), rt.Options{})
	ctx.Server["SCRIPT_NAME"] = "/index.php"
	pool.Release(ctx)

	next := pool.Acquire(httptest.NewRequest("GET", "/next", nil), rt.Options{})
	if got := next.Server["SCRIPT_NAME"]; got != "" {
		t.Errorf("SCRIPT_NAME = %q after release, want empty", got)
	}
	pool.Release(next)
}
