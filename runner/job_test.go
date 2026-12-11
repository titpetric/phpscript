package runner_test

import (
	"io"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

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
