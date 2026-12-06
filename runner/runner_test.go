package runner_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRuntime_RecordError covers the failure a script has no throw to catch:
// one that happened around the script, outside any statement. A request body
// refused for its size is the case it covers. The runtime records the error
// and returns that error. The host sees it; PHP execution is not unwound.
func TestRuntime_RecordError(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	var seen []error
	r.OnError(func(err error) { seen = append(seen, err) })
	if !r.HasErrorHandler() {
		t.Fatal("HasErrorHandler is false after OnError installed one")
	}

	refused := errors.New("the request body is over the limit")
	r.RecordError(refused)
	if len(seen) != 1 || !errors.Is(seen[0], refused) {
		t.Fatalf("the handler received %v, want the one error", seen)
	}

	// A nil error is nothing to report and it does not reach the handler.
	r.RecordError(nil)
	if len(seen) != 1 {
		t.Errorf("the handler received %d errors, want the nil to have been dropped", len(seen))
	}

	// A script sees nothing of it: the program runs to its end.
	var out strings.Builder
	r.ResetSession(&out, nil)
	program, err := r.Load(`<?php echo "ran";`)
	if err != nil {
		t.Fatal(err)
	}
	r.RecordError(errors.New("recorded before the run"))
	if err := r.Run(program); err != nil {
		t.Errorf("a recorded error ended the run: %v", err)
	}
	if got := out.String(); got != "ran" {
		t.Errorf("output = %q, want the program to have run", got)
	}
}
