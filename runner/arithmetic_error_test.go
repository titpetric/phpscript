package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestArithmeticErrors covers the class names a catch clause takes for the two
// arithmetic errors. There is no class hierarchy here: a clause reads the name
// from ThrowableClass and matches "Error" on its suffix, so the name must end
// in Error for `catch (Error $e)` to take it.
func TestArithmeticErrors(t *testing.T) {
	t.Parallel()

	t.Run("arithmetic", func(t *testing.T) {
		err := &rt.ArithmeticError{Message: "Bit shift by negative number"}
		if got, want := err.Error(), "Bit shift by negative number"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
		if got, want := err.ThrowableClass(), "ArithmeticError"; got != want {
			t.Errorf("ThrowableClass() = %q, want %q", got, want)
		}
	})

	t.Run("division by zero", func(t *testing.T) {
		err := &rt.DivisionByZeroError{Message: "Modulo by zero"}
		if got, want := err.Error(), "Modulo by zero"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
		class := err.ThrowableClass()
		if want := "DivisionByZeroError"; class != want {
			t.Errorf("ThrowableClass() = %q, want %q", class, want)
		}
		if class == (&rt.ArithmeticError{}).ThrowableClass() {
			t.Error("the two arithmetic classes report the same name")
		}
	})
}
