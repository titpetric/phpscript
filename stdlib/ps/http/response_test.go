package http_test

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/phpscript/stdlib/ps/http"
)

// TestResponseHeaders covers the header set a script walks with foreach: a
// repeated header is joined with ", ", not dropped. Header() answers one name
// case-insensitively.
func TestResponseHeaders(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		w.Header().Add("Content-Type", "application/json")
		w.Header().Add("Set-Cookie", "a=1")
		w.Header().Add("Set-Cookie", "b=2")
		w.WriteHeader(nethttp.StatusOK)
		w.Write([]byte("{}"))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := http.NewClient(ctx, nil)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	response, err := client.Get(ctx, server.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	got := response.Headers()
	for name, want := range map[string]string{
		"Content-Type": "application/json",
		"Set-Cookie":   "a=1, b=2",
	} {
		if got[name] != want {
			t.Errorf("Headers()[%q] = %q, want %q", name, got[name], want)
		}
	}

	if value := response.Header("content-type"); value != "application/json" {
		t.Errorf("Header(content-type) = %q, want application/json", value)
	}
}
