package runner_test

import (
	"io"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestJobFunc_Run covers the adapter: a function submitted through the adapter
// reaches the worker's runtime as the Job the pool runs; a caller with nothing
// to hang the work on keeps the plain shape. Pool.Submit holds the paths that
// matter for the interface itself.
func TestJobFunc_Run(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	var got *rt.Runtime
	var job rt.Job = rt.JobFunc(func(r *rt.Runtime) { got = r })
	job.Run(r)

	if got != r {
		t.Errorf("the job ran on %p, want the runtime it is handed", got)
	}
}
