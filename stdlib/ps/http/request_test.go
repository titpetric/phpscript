package http_test

import (
	nethttp "net/http"
	"net/http/httptest"
	"testing"
)

// TestMuxRoutesToPHP holds the whole of the routing contract: net/http's
// patterns, the two net/http values handed to the handler, and the path
// segments read back off the request.
func TestMuxRoutesToPHP(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
$mux = new HTTP\Mux();

$mux->handle("GET /hello", function (\HTTP\ResponseWriter $w, \HTTP\Request $r) {
	$w->header()->set("X-Answered-By", "php");
	$w->write("hello " . $r->url->query()->get("name"));
});

$mux->handle("GET /users/{id}", function (\HTTP\ResponseWriter $w, \HTTP\Request $r) {
	(new JSON\Encoder($w))->encode(array("id" => $r->path_value("id")));
});

$mux->handle("POST /echo", function (\HTTP\ResponseWriter $w, \HTTP\Request $r) {
	$w->write($r->method . ":" . $r->form_value("name"));
});

define("MUX", $mux);
`)

	tests := []struct {
		name    string
		request *nethttp.Request
		want    string
	}{
		{
			name:    "query",
			request: httptest.NewRequest(nethttp.MethodGet, "/hello?name=tit", nil),
			want:    "hello tit",
		},
		{
			name:    "path value",
			request: httptest.NewRequest(nethttp.MethodGet, "/users/42", nil),
			want:    "{\"id\":\"42\"}\n",
		},
		{
			name:    "form body",
			request: formRequest("/echo", "name=alice"),
			want:    "POST:alice",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, test.request)
			if response.Code != nethttp.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, nethttp.StatusOK)
			}
			if got := response.Body.String(); got != test.want {
				t.Errorf("body = %q, want %q", got, test.want)
			}
		})
	}
}
