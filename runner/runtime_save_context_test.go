package runner_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestRuntime_SaveContext covers a save taken before a request context replaces the lifecycle one.
func TestRuntime_SaveContext(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	base := rt.Context()
	saved := rt.SaveContext()

	request, cancel := context.WithCancel(context.Background())
	defer cancel()
	rt.SetContext(request)
	if rt.Context() == base {
		t.Fatal("SetContext left the lifecycle context in place")
	}

	rt.RestoreContext(saved)
	if rt.Context() != base {
		t.Errorf("restore did not put the saved context back")
	}
}
