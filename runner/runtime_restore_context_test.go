package runner_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestRuntime_RestoreContext covers the request context a restore cancels.
func TestRuntime_RestoreContext(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	saved := rt.SaveContext()

	request, cancel := context.WithCancel(context.Background())
	defer cancel()
	rt.SetContext(request)
	derived := rt.Context()

	rt.RestoreContext(saved)
	select {
	case <-derived.Done():
	default:
		t.Error("restore left the request context uncancelled")
	}
}
