package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestOperandError(t *testing.T) {
	t.Parallel()
	err := &rt.OperandError{Message: "Unsupported operand types: int8 + int16"}
	if got, want := err.Error(), "Unsupported operand types: int8 + int16"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if got, want := err.ThrowableClass(), "TypeError"; got != want {
		t.Errorf("ThrowableClass() = %q, want %q", got, want)
	}
}
