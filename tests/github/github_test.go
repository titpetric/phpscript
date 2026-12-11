package github_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	chi "github.com/go-chi/chi/v5"

	"github.com/titpetric/phpscript/annotations"
	"github.com/titpetric/phpscript/lint"
)

func routers(t *testing.T, routes map[string]string) map[string]http.Handler {
	t.Helper()
	sources := fstest.MapFS{}
	for name, annotation := range routes {
		sources[name] = &fstest.MapFile{
			Data: []byte("<?php\n" + annotation + "\necho json_encode($_REQUEST);\n"),
		}
	}

	mux := http.NewServeMux()
	if err := annotations.NewRoute(sources).RegisterMux(mux); err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	if err := annotations.NewRoute(sources).Mount(context.Background(), router); err != nil {
		t.Fatal(err)
	}
	return map[string]http.Handler{"servemux": mux, "chi": router}
}

func get(t *testing.T, handler http.Handler, url string) (int, string) {
	t.Helper()
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, url, nil))
	body, err := io.ReadAll(rr.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	return rr.Code, string(body)
}

func lintRoutes(t *testing.T, src string) []lint.Diagnostic {
	t.Helper()
	diags, err := lint.File("route.php", src)
	if err != nil {
		t.Fatal(err)
	}
	var out []lint.Diagnostic
	for _, d := range diags {
		if strings.Contains(d.Message, "route") {
			out = append(out, d)
		}
	}
	return out
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
