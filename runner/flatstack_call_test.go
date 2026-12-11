package runner_test

import (
	"io"
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestFlatStackCall(t *testing.T) {
	t.Parallel()

	t.Run("registered", func(t *testing.T) {
		var out strings.Builder
		r := mustFlatNew(t, &out, rt.Options{})
		r.RegisterFunc("double", func(n int64) int64 { return n * 2 })
		program, err := r.Load(`<?php echo double(3);`)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if err := r.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}
		if got := out.String(); got != "6" {
			t.Errorf("output = %q, want 6", got)
		}
	})

	t.Run("undefined", func(t *testing.T) {
		r := mustFlatNew(t, io.Discard, rt.Options{})
		program, err := r.Load(`<?php missing();`)
		if err != nil {
			t.Fatalf("load: %v", err)
		}
		if err := r.Run(program); err == nil {
			t.Error("an undefined function reported no error")
		}
	})
}
