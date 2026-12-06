package core_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// TestEnvironment covers the putenv/getenv pair reading one map on the runtime.
func TestEnvironment(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	putenv, ok := rt.Callable("putenv")
	if !ok {
		t.Fatal("putenv is not registered")
	}
	getenv, ok := rt.Callable("getenv")
	if !ok {
		t.Fatal("getenv is not registered")
	}

	if got, err := getenv("PHPSCRIPT_TEST_VAR"); err != nil {
		t.Fatalf("getenv: %v", err)
	} else if got != false {
		t.Errorf("getenv() on an unset name = %#v, want false", got)
	}

	if got, err := putenv("PHPSCRIPT_TEST_VAR=1"); err != nil {
		t.Fatalf("putenv: %v", err)
	} else if got != true {
		t.Errorf("putenv() = %#v, want true", got)
	}
	if got, err := getenv("PHPSCRIPT_TEST_VAR"); err != nil {
		t.Fatalf("getenv: %v", err)
	} else if got != "1" {
		t.Errorf("getenv() = %#v, want \"1\"", got)
	}

	if _, err := putenv("PHPSCRIPT_TEST_VAR"); err != nil {
		t.Fatalf("putenv: %v", err)
	}
	if got, err := getenv("PHPSCRIPT_TEST_VAR"); err != nil {
		t.Fatalf("getenv: %v", err)
	} else if got != false {
		t.Errorf("getenv() after the bare-name form = %#v, want false", got)
	}

	if _, err := putenv("PHPSCRIPT_TEST_VAR="); err != nil {
		t.Fatalf("putenv: %v", err)
	}
	if got, err := getenv("PHPSCRIPT_TEST_VAR"); err != nil {
		t.Fatalf("getenv: %v", err)
	} else if got != "" {
		t.Errorf("getenv() on a name set to the empty string = %#v, want \"\"", got)
	}
}
