package runner_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	rt "github.com/titpetric/phpscript/runner"
)

// TestErrors covers the wording and the class name of every error type a
// script sees: exit, the time limit, the argument count, a type mismatch, an
// undefined constant and a host panic.
func TestErrors(t *testing.T) {
	t.Parallel()

	t.Run("exit", func(t *testing.T) {
		err := &rt.ExitError{Code: 3}
		if got, want := err.Error(), "exit(3)"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
		if got := err.ScriptExit(); got != 3 {
			t.Errorf("ScriptExit() = %d, want 3", got)
		}

		var exit interface{ ScriptExit() int } = err
		if got := exit.ScriptExit(); got != 3 {
			t.Errorf("through the interface, ScriptExit() = %d, want 3", got)
		}
	})

	t.Run("is exit", func(t *testing.T) {
		exit, ok := rt.IsExit(fmt.Errorf("while running: %w", &rt.ExitError{Code: 7}))
		if !ok {
			t.Fatal("IsExit() = false on a wrapped ExitError")
		}
		if exit.Code != 7 {
			t.Errorf("the unwrapped error carries code %d, want 7", exit.Code)
		}

		if _, ok := rt.IsExit(errors.New("ordinary failure")); ok {
			t.Error("IsExit() = true on an error that is not an exit")
		}
		if _, ok := rt.IsExit(nil); ok {
			t.Error("IsExit(nil) = true")
		}
	})

	t.Run("time limit", func(t *testing.T) {
		for _, tc := range []struct {
			err  rt.TimeLimitError
			want string
		}{
			{rt.TimeLimitError{Limit: time.Second}, "Maximum execution time of 1 second exceeded"},
			{rt.TimeLimitError{Limit: 30 * time.Second}, "Maximum execution time of 30 seconds exceeded"},
			{rt.TimeLimitError{Limit: 1500 * time.Millisecond}, "Maximum execution time of 1.5s exceeded"},
			{rt.TimeLimitError{Aborted: true}, "Script ended: the client closed the connection"},
		} {
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		}
	})

	t.Run("argument count", func(t *testing.T) {
		for _, tc := range []struct {
			err  rt.ArgumentCountError
			want string
		}{
			{rt.ArgumentCountError{Name: "substr", Want: 3, Got: 4}, "substr() expects at most 3 arguments, 4 given"},
			{rt.ArgumentCountError{Name: "strlen", Want: 1, Got: 2}, "strlen() expects at most 1 argument, 2 given"},
			{rt.ArgumentCountError{Want: 1, Got: 2}, "call() expects at most 1 argument, 2 given"},
		} {
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		}

		if got, want := (&rt.ArgumentCountError{}).ThrowableClass(), "ArgumentCountError"; got != want {
			t.Errorf("ThrowableClass() = %q, want %q", got, want)
		}
	})

	t.Run("type", func(t *testing.T) {
		err := &rt.TypeError{Name: "str_repeat", Position: 2, Want: "int", Got: "string"}
		want := "str_repeat(): Argument #2 must be of type int, string given"
		if got := err.Error(); got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
		if got := (&rt.TypeError{Position: 1, Want: "int", Got: "array"}).Error(); got == "" {
			t.Error("Error() on a nameless TypeError answered nothing")
		}
		if got, want := err.ThrowableClass(), "TypeError"; got != want {
			t.Errorf("ThrowableClass() = %q, want %q", got, want)
		}
	})

	t.Run("undefined constant", func(t *testing.T) {
		err := &rt.UndefinedConstantError{Name: "MY_FLAG"}
		if got, want := err.Error(), `Undefined constant "MY_FLAG"`; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
		if got, want := err.ThrowableClass(), "RuntimeException"; got != want {
			t.Errorf("ThrowableClass() = %q, want %q", got, want)
		}
	})

	t.Run("host panic", func(t *testing.T) {
		err := &rt.HostPanicError{Callable: "Storage::open", Value: "nil map"}
		if got, want := err.Error(), "host panic in Storage::open: nil map"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})
}
