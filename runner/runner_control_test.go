package runner_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestCatch covers the clause a try enters: the declared type matches the name
// the throwable records, Exception and Error split on the name's suffix, and a
// union takes the error when any alternative does. There is no hierarchy: a
// RuntimeException does not reach a LogicException clause.
func TestCatch(t *testing.T) {
	t.Parallel()

	const notFound = `class NotFound { public $message = "boom"; } `
	setup := func(r *rt.Runtime) {
		r.RegisterFunc("boom", func() error { return errors.New("plain") })
		r.RegisterFunc("want_int", func(n int) {})
		r.RegisterFunc("want_one", func(int64) {})
	}
	for _, tc := range []struct {
		name    string
		src     string
		want    string
		wantErr bool
	}{
		{
			name: "exception clause",
			src:  notFound + `try { throw new NotFound; } catch (Exception $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name:    "error clause misses a class not ending in Error",
			src:     notFound + `try { throw new NotFound; } catch (Error $e) { echo "wrong"; }`,
			wantErr: true,
		},
		{
			name: "exact class in any case",
			src:  notFound + `try { throw new NotFound; } catch (notfound $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name: "Throwable takes anything",
			src:  notFound + `try { throw new NotFound; } catch (Throwable $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name: "no hierarchy",
			src:  `class LogicFailure { public $message = "x"; } try { throw new LogicFailure; } catch (LogicException $e) { echo "wrong"; } catch (LogicFailure $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name:    "a parent clause does not take a child",
			src:     notFound + `try { throw new NotFound; } catch (RuntimeException $e) { echo "wrong"; }`,
			wantErr: true,
		},
		{
			name: "union",
			src:  notFound + `try { throw new NotFound; } catch (LogicException|NotFound $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name: "Error takes a name ending in Error",
			src:  `try { 1 % 0; } catch (Error $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name:    "Exception misses a name ending in Error",
			src:     `try { 1 % 0; } catch (Exception $e) { echo "wrong"; }`,
			wantErr: true,
		},
		{
			name: "a binding's error reaches any clause",
			src:  `try { boom(); } catch (Exception $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name: "a type error names its class",
			src:  `try { want_int("text"); } catch (TypeError $e) { echo "caught"; }`,
			want: "caught",
		},
		{
			name:    "a type error is not an Exception",
			src:     `try { want_int("text"); } catch (Exception $e) { echo "wrong"; }`,
			wantErr: true,
		},
		{
			name: "an argument count error names its class",
			src:  `try { want_one(1, 2); } catch (ArgumentCountError $e) { echo "caught"; }`,
			want: "caught",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runGlobalsWith(t, nil, setup, `<?php `+tc.src)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("the throw did not propagate: %q", out)
				}
				return
			}
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if out != tc.want {
				t.Errorf("output = %q, want %q", out, tc.want)
			}
		})
	}
}

// TestCatchGoRuntime covers the go runtime's one catch type: error, in any
// case. A clause naming a PHP class does not take it.
func TestCatchGoRuntime(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	r := mustNew(t, &out, rt.Options{Runtime: rt.RuntimeGo})
	r.RegisterFunc("boom", func() error { return errors.New("plain") })
	program, err := r.Load(`<?php try { boom(); } catch (error $e) { echo "caught"; }`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := out.String(); got != "caught" {
		t.Errorf("output = %q, want %q", got, "caught")
	}
}

// TestThrowValue covers the value each runtime accepts in a throw. A go throw
// takes an error and refuses everything else; the php runtime renders a string
// and wraps a declared instance.
func TestThrowValue(t *testing.T) {
	t.Parallel()

	_, err := runGlobals(t, nil, `<?php throw "text";`)
	if err == nil || err.Error() != "uncaught exception: text" {
		t.Errorf("php throw of a string answered %v", err)
	}

	var out strings.Builder
	r := mustNew(t, &out, rt.Options{Runtime: rt.RuntimeGo})
	program, err := r.Load(`<?php throw "text";`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	err = r.Run(program)
	var typeErr *rt.TypeError
	if !errors.As(err, &typeErr) {
		t.Fatalf("go throw of a string answered %T, want *TypeError", err)
	}
	if got, want := typeErr.Error(), "throw(): Argument #1 must be of type error, string given"; got != want {
		t.Errorf("message: got %q, want %q", got, want)
	}

	r.RegisterFunc("boom", func() error { return errors.New("exploded") })
	program, err = r.Load(`<?php throw boom();`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err == nil || err.Error() != "exploded" {
		t.Errorf("go throw of an error answered %v, want the error itself", err)
	}
}

// TestNoInheritanceAtRuntime is the executable form of a design decision:
// phpscript has no OOP, and `extends` confers nothing. docs/design.md refuses
// it; read that before changing this test.
func TestNoInheritanceAtRuntime(t *testing.T) {
	t.Parallel()
	// model.Class may record what a declaration listed and Implements stays:
	// a list of names a class checks against, and no member arrives through
	// it. A parent is different, and forbidden: a class that has one would
	// start acquiring members it did not declare.
	for _, name := range []string{"Parent", "Extends", "Parents", "Super", "Base"} {
		if _, found := reflect.TypeOf(model.Class{}).FieldByName(name); found {
			t.Fatalf("model.Class has a %s field: phpscript has no inheritance, `extends` is recorded on model.ClassDecl for the formatter only. See docs/design.md.", name)
		}
	}

	// A class declaring `extends RuntimeException` counts as that class alone,
	// to a catch clause and to instanceof alike.
	out, err := runGlobals(t, nil, `<?php
class NotFound extends RuntimeException {}
try { throw new NotFound; } catch (RuntimeException $e) { echo "wrong"; } catch (NotFound $e) { echo "caught"; }
`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got, want := out, "caught"; got != want {
		t.Errorf("catch output = %q, want %q", got, want)
	}

	out, err = runGlobals(t, nil, `<?php
class NotFound extends RuntimeException {}
echo new NotFound instanceof RuntimeException ? "wrong" : "";
echo new NotFound instanceof notfound ? "caught" : "";
`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got, want := out, "caught"; got != want {
		t.Errorf("instanceof output = %q, want %q", got, want)
	}
}
