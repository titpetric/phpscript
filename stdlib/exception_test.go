package stdlib_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/titpetric/phpscript/stdlib"
)

func TestException(t *testing.T) {
	t.Parallel()
	exception, err := stdlib.NewException("boom", 7)
	if err != nil {
		t.Fatalf("NewException() = %v, want no error from constructing one", err)
	}
	if exception.Message != "boom" || exception.Code != 7 || exception.Class != "Exception" {
		t.Fatalf("exception = %+v", exception)
	}

	exception.Message = "changed"
	exception.Code = 404
	if exception.GetMessage() != "changed" || exception.GetCode() != 404 {
		t.Errorf("after a field write, exception = %+v", exception)
	}
}

func TestException_ThrowableClass(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name  string
		class string
		want  string
	}{
		{name: "no class recorded", want: "Exception"},
		{name: "base", class: "Exception", want: "Exception"},
		{name: "SPL", class: "InvalidArgumentException", want: "InvalidArgumentException"},
		{name: "error", class: "DivisionByZeroError", want: "DivisionByZeroError"},
	} {
		t.Run(test.name, func(t *testing.T) {
			exception := &stdlib.Exception{Message: "boom", Class: test.class}
			if got := exception.ThrowableClass(); got != test.want {
				t.Errorf("ThrowableClass() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestException_GetCode(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		code int
		want int
	}{
		{name: "default", want: 0},
		{name: "recorded", code: 7, want: 7},
		{name: "negative", code: -1, want: -1},
	} {
		t.Run(test.name, func(t *testing.T) {
			exception, err := stdlib.NewException("boom", test.code)
			if err != nil {
				t.Fatal(err)
			}
			if got := exception.GetCode(); got != test.want {
				t.Errorf("GetCode() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestException_GetMessage(t *testing.T) {
	t.Parallel()
	exception, err := stdlib.NewException("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := exception.GetMessage(); got != "" {
		t.Errorf("GetMessage() = %q, want an empty string", got)
	}

	exception.Message = "connection refused"
	if got := exception.GetMessage(); got != "connection refused" {
		t.Errorf("GetMessage() = %q, want the message the script wrote", got)
	}
}

func TestException_Error(t *testing.T) {
	t.Parallel()
	exception := &stdlib.Exception{Message: "connection refused", Code: 7, Class: "RuntimeException"}

	var err error = exception
	if got := err.Error(); got != "connection refused" {
		t.Errorf("Error() = %q, want the message alone", got)
	}

	wrapped := fmt.Errorf("serving the request: %w", err)
	var found *stdlib.Exception
	if !errors.As(wrapped, &found) {
		t.Fatal("errors.As did not find the Exception through a wrapper")
	}
	if found.ThrowableClass() != "RuntimeException" || found.GetCode() != 7 {
		t.Errorf("the unwrapped exception = %+v", found)
	}
}
