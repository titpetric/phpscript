package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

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
