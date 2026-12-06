package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestOperandError covers the class a script catches an operation between two
// widths under. php words the refusal "Unsupported operand types" and raises
// TypeError for it, and the name a catch clause reads is that class and not
// the Go type's own.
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
