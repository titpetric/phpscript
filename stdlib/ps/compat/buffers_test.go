package compat_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps/compat"
)

// TestRegisterBuffers covers the functions the installer binds.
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
