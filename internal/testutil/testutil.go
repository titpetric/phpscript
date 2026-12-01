// Package testutil builds runtimes for tests.
package testutil

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/runner"
)

// Runtime returns a runtime, failing tb on a class map runner.New refuses.
func Runtime(tb testing.TB, w io.Writer, opts runner.Options) *runner.Runtime {
	tb.Helper()
	rt, err := runner.New(w, opts)
	if err != nil {
		tb.Fatalf("new runtime: %v", err)
	}
	return rt
}

// FlatRuntime returns a flat bytecode runtime, failing tb on a class map flatstack.New refuses.
func FlatRuntime(tb testing.TB, w io.Writer, opts runner.Options) *runner.Runtime {
	tb.Helper()
	rt, err := flatstack.New(w, opts)
	if err != nil {
		tb.Fatalf("new flat runtime: %v", err)
	}
	return rt
}
