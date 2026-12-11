package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestRuntimeException(t *testing.T) {
	t.Parallel()
	err := rt.NewRuntimeException("out of memory", 12)

	if got, want := err.Error(), "out of memory"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if got, want := err.GetMessage(), "out of memory"; got != want {
		t.Errorf("GetMessage() = %q, want %q", got, want)
	}
	if got := err.GetCode(); got != 12 {
		t.Errorf("GetCode() = %d, want 12", got)
	}
	if got, want := err.ThrowableClass(), "RuntimeException"; got != want {
		t.Errorf("ThrowableClass() = %q, want %q", got, want)
	}

	var catchable interface{ ThrowableClass() string } = err
	if got, want := catchable.ThrowableClass(), "RuntimeException"; got != want {
		t.Errorf("through the interface a catch clause reads, ThrowableClass() = %q, want %q", got, want)
	}

	zero := rt.NewRuntimeException("", 0)
	if zero.Error() != "" || zero.GetCode() != 0 {
		t.Errorf("an empty exception answered %q and %d", zero.Error(), zero.GetCode())
	}
}
