package runner_test

import (
	"bytes"
	"io"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRuntime_Output covers the output stack: nesting a redirection, ending
// it, the depth ob_get_level() reads, and the writer each echo reaches.
func TestRuntime_Output(t *testing.T) {
	t.Parallel()

	t.Run("push", func(t *testing.T) {
		var outer, inner bytes.Buffer
		base := &bytes.Buffer{}
		r := mustNew(t, base, rt.Options{})

		r.PushOutput(&outer)
		if _, err := io.WriteString(r.Output(), "outer"); err != nil {
			t.Fatalf("writing to the captured output: %v", err)
		}

		r.PushOutput(&inner)
		if _, err := io.WriteString(r.Output(), "inner"); err != nil {
			t.Fatalf("writing to the nested output: %v", err)
		}

		if got, want := inner.String(), "inner"; got != want {
			t.Errorf("the innermost writer holds %q, want %q", got, want)
		}
		if got, want := outer.String(), "outer"; got != want {
			t.Errorf("the enclosing writer holds %q, want %q", got, want)
		}
		if base.Len() != 0 {
			t.Errorf("the runtime writer holds %q while a redirection is active", base.String())
		}
	})

	t.Run("pop", func(t *testing.T) {
		var captured bytes.Buffer
		base := &bytes.Buffer{}
		r := mustNew(t, base, rt.Options{})

		if r.PopOutput() {
			t.Error("PopOutput() = true with no redirection active")
		}

		r.PushOutput(&captured)
		r.PushOutput(nil)
		if r.Output() == io.Writer(&captured) {
			t.Error("a nil push left the enclosing writer innermost")
		}

		if !r.PopOutput() {
			t.Error("PopOutput() = false after a nil push")
		}
		if r.Output() != io.Writer(&captured) {
			t.Error("the enclosing writer is not innermost after the pop")
		}
		if !r.PopOutput() {
			t.Error("PopOutput() = false with one redirection left")
		}
		if r.Output() != io.Writer(base) {
			t.Error("Output() is not the runtime writer after the last pop")
		}
	})

	t.Run("depth", func(t *testing.T) {
		r := mustNew(t, io.Discard, rt.Options{})
		if got := r.OutputDepth(); got != 0 {
			t.Errorf("OutputDepth() = %d on a fresh runtime, want 0", got)
		}

		r.PushOutput(&bytes.Buffer{})
		r.PushOutput(&bytes.Buffer{})
		if got := r.OutputDepth(); got != 2 {
			t.Errorf("OutputDepth() = %d after two pushes, want 2", got)
		}

		r.PopOutput()
		if got := r.OutputDepth(); got != 1 {
			t.Errorf("OutputDepth() = %d after a pop, want 1", got)
		}

		r.Reset(io.Discard, nil)
		if got := r.OutputDepth(); got != 0 {
			t.Errorf("OutputDepth() = %d after a reset, want 0", got)
		}
	})

	t.Run("writer", func(t *testing.T) {
		base := &bytes.Buffer{}
		r := mustNew(t, base, rt.Options{})
		if r.Output() != io.Writer(base) {
			t.Error("Output() is not the writer the runtime was built on")
		}

		if _, err := io.WriteString(r.Output(), "body"); err != nil {
			t.Fatalf("writing to the runtime output: %v", err)
		}
		if got, want := base.String(), "body"; got != want {
			t.Errorf("the runtime writer holds %q, want %q", got, want)
		}
	})
}
