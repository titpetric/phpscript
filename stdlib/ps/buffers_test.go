package ps_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	compat "github.com/titpetric/phpscript/stdlib/ps"
)

func TestBuffersReuse(t *testing.T) {
	t.Parallel()
	got := runCompatScript(t, `<?php ob_start(); echo "first"; $first = ob_get_clean(); ob_start(); echo "second-value"; $second = ob_get_clean(); echo $first . "/" . $second;`)
	if got != "first/second-value" {
		t.Fatalf("output = %q, want %q", got, "first/second-value")
	}
}

func TestRegisterBuffers(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	compat.RegisterBuffers(rt)
	for _, name := range []string{"ob_start", "ob_get_level", "ob_get_contents"} {
		if _, ok := rt.LookupFunc(name); !ok {
			t.Errorf("RegisterBuffers installed no %s", name)
		}
	}
}
