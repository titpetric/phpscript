package runner_test

import (
	"errors"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestObjectError covers the error a thrown instance travels as. An object is
// not an error; it needs a wrapper to take the path a built-in throwable takes.
// The recorded class both filters a catch clause and answers get_class(), and
// the object a catch clause binds is the thrown instance and not the wrapper.
func TestObjectError(t *testing.T) {
	t.Parallel()

	const class = `class AppException { public $message; function __construct($m) { $this->message = $m; } }`

	t.Run("uncaught", func(t *testing.T) {
		_, err := runGlobals(t, nil, `<?php `+class+` throw new AppException("no such invoice");`)
		if err == nil {
			t.Fatal("an uncaught throw ended without an error")
		}
		if got, want := err.Error(), "AppException: no such invoice"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})

	t.Run("rendering", func(t *testing.T) {
		_, err := runGlobals(t, nil, `<?php class AppException {} throw new AppException;`)
		if err == nil {
			t.Fatal("an uncaught throw ended without an error")
		}
		if got, want := err.Error(), "uncaught exception: AppException"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})

	t.Run("catch value", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php `+class+`
try {
	throw new AppException("no such invoice");
} catch (Exception $e) {
	echo $e instanceof AppException ? "object" : "error";
}
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "object"; out != want {
			t.Errorf("the catch clause bound %q, want %q", out, want)
		}

		out, err = runGlobalsWith(t, nil, func(r *rt.Runtime) {
			r.RegisterFunc("boom", func() error { return errors.New("no such table") })
		}, `<?php `+class+`
try {
	boom();
} catch (Exception $e) {
	echo $e instanceof AppException ? "object" : "error";
}
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "error"; out != want {
			t.Errorf("the catch clause bound %q, want %q", out, want)
		}
	})
}
