package runner_test

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func runRedeclare(t *testing.T, src string, files fstest.MapFS) (string, error) {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := mustRuntime(t, &out, runner.Options{SAPI: "cli", RootFS: files})
	stdlib.Register(rt)
	runErr := rt.Run(prog)
	return out.String(), runErr
}

func TestRedeclaringAFunctionFails(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "twice in one file",
			src:  "<?php\nfunction a() { return 1; }\nfunction a() { return 2; }\n",
			want: "Cannot redeclare function a() (previously declared in an earlier declaration)",
		},
		{
			name: "over a registered binding",
			src:  "<?php\nfunction strlen($s) { return 0; }\n",
			want: "Cannot redeclare function strlen()",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := runRedeclare(t, test.src, nil)
			if err == nil {
				t.Fatal("run returned nil error")
			}
			if err.Error() != test.want {
				t.Errorf("error = %q, want %q", err, test.want)
			}
			var redeclared *runner.RedeclareError
			if !errors.As(err, &redeclared) {
				t.Fatalf("error is %T, want *runner.RedeclareError", err)
			}
			if got := redeclared.ThrowableClass(); got != "Exception" {
				t.Errorf("ThrowableClass() = %q, want %q", got, "Exception")
			}
		})
	}
}

func TestRedeclaringThroughAnIncludeIsCatchable(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{
		"dup.php": {Data: []byte("<?php\nfunction dup() { return 1; }\nfunction dup() { return 2; }\n")},
	}
	out, err := runRedeclare(t, `<?php
try {
	include "dup.php";
} catch (Exception $e) {
	echo "caught: ", get_class($e), ": ", $e->getMessage();
}
`, files)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	want := "caught: Exception: Cannot redeclare function dup() (previously declared in /dup.php:2) in /dup.php on line 3"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestRedeclareNamesTheWholePathBelowTheRoot(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{
		"a/b/c/deep.php": {Data: []byte("<?php\n\nfunction deepfn() { return 1; }\n\nfunction deepfn() { return 2; }\n")},
	}
	_, err := runRedeclare(t, `<?php
include "a/b/c/deep.php";
`, files)
	if err == nil {
		t.Fatal("run returned nil error")
	}
	want := "Cannot redeclare function deepfn() (previously declared in /a/b/c/deep.php:3) in /a/b/c/deep.php on line 5"
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestDeclaringTheSameFunctionAfterResetSucceeds(t *testing.T) {
	t.Parallel()
	src := "<?php\nfunction reused() { return 7; }\necho reused();"
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var first strings.Builder
	rt := mustRuntime(t, &first, runner.Options{SAPI: "cli"})
	stdlib.Register(rt)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("first run: %v", err)
	}

	var second strings.Builder
	rt.ResetSession(&second, nil)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if first.String() != "7" || second.String() != "7" {
		t.Errorf("output = %q then %q, want %q twice", first.String(), second.String(), "7")
	}
	rt.ResetSession(&second, nil)
	if rt.FunctionExists("reused") {
		t.Error("FunctionExists(reused) is true after a reset that did not declare it")
	}
}

func TestRedeclareError_Error(t *testing.T) {
	t.Parallel()
	at := runner.FuncSite{File: "app/index.php", Line: 12}
	previous := runner.FuncSite{File: "lib/helpers.php", Line: 3}

	cases := map[string]struct {
		err  *runner.RedeclareError
		want string
	}{
		"both sites": {
			err:  &runner.RedeclareError{Name: "greet", At: at, Previous: previous},
			want: "Cannot redeclare function greet() (previously declared in lib/helpers.php:3) in app/index.php on line 12",
		},
		"a registered binding": {
			err:  &runner.RedeclareError{Name: "strlen", At: at, Builtin: true},
			want: "Cannot redeclare function strlen() in app/index.php on line 12",
		},
		"no line": {
			err:  &runner.RedeclareError{Name: "greet", At: runner.FuncSite{File: "app/index.php"}, Builtin: true},
			want: "Cannot redeclare function greet() in app/index.php",
		},
		"no file": {
			err:  &runner.RedeclareError{Name: "greet", Builtin: true},
			want: "Cannot redeclare function greet()",
		},
	}
	for name, test := range cases {
		if got := test.err.Error(); got != test.want {
			t.Errorf("%s: Error() = %q, want %q", name, got, test.want)
		}
	}
}

func TestRedeclareError_GetMessage(t *testing.T) {
	t.Parallel()
	err := &runner.RedeclareError{
		Name:     "greet",
		At:       runner.FuncSite{File: "app/index.php", Line: 12},
		Previous: runner.FuncSite{File: "lib/helpers.php", Line: 3},
	}
	if got := err.GetMessage(); got != err.Error() {
		t.Errorf("GetMessage() = %q, want the error text %q", got, err.Error())
	}
	if want := "Exception"; err.ThrowableClass() != want {
		t.Errorf("ThrowableClass() = %q, want %q", err.ThrowableClass(), want)
	}
}

func TestRedeclareError_GetCode(t *testing.T) {
	t.Parallel()
	err := &runner.RedeclareError{Name: "greet"}
	if got := err.GetCode(); got != 0 {
		t.Errorf("GetCode() = %d, want 0", got)
	}
}
