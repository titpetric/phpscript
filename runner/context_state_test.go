package runner_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

func TestContextState(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	base := rt.Context()
	var saved runner.ContextState = rt.SaveContext()

	request, cancel := context.WithCancel(context.Background())
	defer cancel()
	rt.SetContext(request)
	rt.RestoreContext(saved)

	if got := rt.Context(); got != base {
		t.Errorf("context after restore is not the saved one")
	}
}
