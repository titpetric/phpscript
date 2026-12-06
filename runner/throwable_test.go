package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestThrowable covers the predicate that separates a PHP throwable from an
// error a Go binding returned. ThrowableClass reads the class off the value,
// because every SPL name maps to a single Go type here: reflection would
// report "Exception" for an InvalidArgumentException.
func TestThrowable(t *testing.T) {
	t.Parallel()
	var thrown rt.Throwable = &rt.TypeError{Name: "str_repeat", Position: 1, Want: "int", Got: "string"}
	if got, want := thrown.ThrowableClass(), "TypeError"; got != want {
		t.Errorf("ThrowableClass() = %q, want %q", got, want)
	}
	if thrown.Error() == "" {
		t.Error("a Throwable rendered an empty message")
	}
}
