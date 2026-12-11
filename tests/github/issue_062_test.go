package github_test

import (
	"net/http"
	"testing"
)

func Test_Issue062(t *testing.T) {
	t.Parallel()
	routes := map[string]string{
		"files.php": "// @route GET /c/{tail...}",
	}
	for name, serve := range routers(t, routes) {
		t.Run(name, func(t *testing.T) {
			for _, test := range []struct{ url, want string }{
				{"/c/one/two", `{"tail":"one/two"}`},
				{"/c/one", `{"tail":"one"}`},
				{"/c/a/b/c/d", `{"tail":"a/b/c/d"}`},
			} {
				status, body := get(t, serve, test.url)
				if status != http.StatusOK || body != test.want {
					t.Fatalf("%s: status = %d, body = %q, want %q", test.url, status, body, test.want)
				}
			}
		})
	}
}
