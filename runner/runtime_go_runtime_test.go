package runner_test

import (
	"io"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRuntime_GoRuntime covers the runtime mode the accessor reports.
func TestRuntime_GoRuntime(t *testing.T) {
	if mustNew(t, io.Discard, rt.Options{}).GoRuntime() {
		t.Error("the default runtime is go")
	}
	if !mustNew(t, io.Discard, rt.Options{Runtime: rt.RuntimeGo}).GoRuntime() {
		t.Error("the go runtime is not go")
	}
}
