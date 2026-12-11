package github_test

import (
	"net/http"
	"testing"
)

func Test_Issue060(t *testing.T) {
	t.Parallel()
	routes := map[string]string{
		"bad.php": "// @route GET /a/{module=users}",
	}
	for name, serve := range routers(t, routes) {
		t.Run(name, func(t *testing.T) {
			status, body := get(t, serve, "/a/anything")
			if status != http.StatusNotFound {
				t.Fatalf("status = %d, body = %q, want 404", status, body)
			}
		})
	}
}

func Test_Issue060Lint(t *testing.T) {
	t.Parallel()
	diags := lintRoutes(t, "<?php\n// @route GET /a/{module=users}\n")
	if len(diags) != 1 {
		t.Fatalf("diagnostics = %v, want one", diags)
	}
	if diags[0].Line != 2 {
		t.Fatalf("line = %d, want 2", diags[0].Line)
	}
	want := "invalid route parameter {module=users}"
	if !contains(diags[0].Message, want) {
		t.Fatalf("message = %q, want it to contain %q", diags[0].Message, want)
	}
}
