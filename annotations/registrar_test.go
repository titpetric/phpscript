package annotations_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/annotations"
)

type recordingRegistrar struct {
	handled  []string
	handlers map[string]http.Handler
}

func (r *recordingRegistrar) Handle(method string, path string, handler http.Handler) {
	if r.handlers == nil {
		r.handlers = map[string]http.Handler{}
	}
	pattern := method + " " + path
	r.handled = append(r.handled, pattern)
	r.handlers[pattern] = handler
}

func (r *recordingRegistrar) body(t *testing.T, pattern string) string {
	t.Helper()

	handler, ok := r.handlers[pattern]
	if !ok {
		t.Fatalf("%q was not registered, got %v", pattern, r.handled)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	return response.Body.String()
}

var testRegistrarFileSystem = fstest.MapFS{
	"a_duplicate.php": {Data: []byte(`<?php
// @route GET /duplicate
echo "first";
`)},
	"refused.php": {Data: []byte(`<?php
// @route GET /files/{module=users}
echo "refused";
`)},
	"users/show.php": {Data: []byte(`<?php
// @route GET /users/{id}
// @route POST /users/{id}
echo "user";
`)},
	"z_duplicate.php": {Data: []byte(`<?php
// @route GET /duplicate
echo "last";
`)},
}

func TestRegistrar(t *testing.T) {
	t.Parallel()
	registrar := &recordingRegistrar{}
	if err := annotations.NewRoute(testRegistrarFileSystem).Register(registrar); err != nil {
		t.Fatal(err)
	}

	got := slices.Clone(registrar.handled)
	slices.Sort(got)
	want := []string{
		"GET /duplicate",
		"GET /duplicate",
		"GET /users/{id}",
		"POST /users/{id}",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("registered %v, want %v", got, want)
	}

	if body := registrar.body(t, "GET /users/{id}"); body != "user" {
		t.Errorf("the handler wrote %q, want the output of the file the tag was in", body)
	}
}

func TestRoute_Register(t *testing.T) {
	t.Parallel()
	registrar := &recordingRegistrar{}
	if err := annotations.NewRoute(testRegistrarFileSystem).Register(registrar); err != nil {
		t.Fatal(err)
	}

	for _, pattern := range registrar.handled {
		if pattern == "GET /files/{module=users}" {
			t.Errorf("a path the grammar refuses was registered: %v", registrar.handled)
		}
	}
	if body := registrar.body(t, "GET /duplicate"); body != "last" {
		t.Errorf("the duplicate pattern kept %q, want the file registered last", body)
	}

	if err := annotations.NewRoute(testRegistrarFileSystem).Register(nil); err == nil {
		t.Error("a nil registrar was accepted, so the routes went nowhere")
	}
}
