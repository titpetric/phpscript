package testutil_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestRuntime covers the runtime each helper returns: the tree-walker and the
// flat bytecode runtime.
func TestRuntime(t *testing.T) {
	t.Parallel()

	t.Run("tree runtime", func(t *testing.T) {
		t.Parallel()
		if rt := testutil.Runtime(t, io.Discard, runner.Options{}); rt == nil {
			t.Fatal("Runtime answered nil")
		}
	})

	t.Run("flat runtime", func(t *testing.T) {
		t.Parallel()
		if rt := testutil.FlatRuntime(t, io.Discard, runner.Options{}); rt == nil {
			t.Fatal("FlatRuntime answered nil")
		}
	})
}
