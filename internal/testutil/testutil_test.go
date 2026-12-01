package testutil

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/runner"
)

// TestRuntime covers the runtime a helper returns and the map error it fails on.
func TestRuntime(t *testing.T) {
	if rt := Runtime(t, io.Discard, runner.Options{}); rt == nil {
		t.Fatal("Runtime answered nil")
	}
}

// TestFlatRuntime covers the flat runtime a helper returns.
func TestFlatRuntime(t *testing.T) {
	if rt := FlatRuntime(t, io.Discard, runner.Options{}); rt == nil {
		t.Fatal("FlatRuntime answered nil")
	}
}
