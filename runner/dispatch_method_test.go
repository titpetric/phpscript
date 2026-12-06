package runner_test

import (
	"errors"
	"testing"
	"time"

	rt "github.com/titpetric/phpscript/runner"
)

var dispatchFail = errors.New("no such table")

// methodReceiver answers the method-call errors a script can raise.
type methodReceiver struct{}

func (methodReceiver) Get() string           { return "get" }
func (methodReceiver) TakeInt(n int64) int64 { return n }
func (methodReceiver) Fail() error           { return dispatchFail }

// TestMethodCallError covers the name a method call's error reports: the arity
// and type errors name the method the script spelled. An unrelated error
// reaches the script unchanged.
func TestMethodCallError(t *testing.T) {
	t.Parallel()
	globals := map[string]any{"recv": methodReceiver{}}

	_, err := runGlobals(t, globals, `<?php $recv->get("a", "b");`)
	var count *rt.ArgumentCountError
	if !errors.As(err, &count) || count.Name != "get" {
		t.Errorf("the arity error = %v, want it named get", err)
	}

	_, err = runGlobals(t, globals, `<?php $recv->take_int("x");`)
	var mismatch *rt.TypeError
	if !errors.As(err, &mismatch) || mismatch.Name != "take_int" {
		t.Errorf("the type error = %v, want it named take_int", err)
	}

	_, err = runGlobals(t, globals, `<?php $recv->fail();`)
	if !errors.Is(err, dispatchFail) {
		t.Errorf("an unrelated error answered %v, want the error itself", err)
	}
}

// TestThrowableMethod covers PHP's Throwable method set over any Go error. A
// catch clause binds a thrown Exception, an error a binding returned, or a
// converted panic alike.
func TestThrowableMethod(t *testing.T) {
	t.Parallel()

	t.Run("returned error", func(t *testing.T) {
		err := errors.New("no such table")
		out, runErr := runGlobalsWith(t, map[string]any{}, func(r *rt.Runtime) {
			r.RegisterFunc("boom", func() error { return err })
		}, `<?php
try {
	boom();
} catch (Exception $e) {
	echo $e->getMessage(), "|", $e->getCode(), "|", $e->getFile(), "|", $e->getLine(), "|", $e->getTraceAsString();
}`)
		if runErr != nil {
			t.Fatalf("run: %v", runErr)
		}
		if want := "no such table|0||0|#0 {main}"; out != want {
			t.Errorf("Throwable methods = %q, want %q", out, want)
		}
	})

}

// TestFold covers PHP's case-insensitive method resolution and its retry
// without underscores, then property access on a Go struct with the same
// ladder: `$t->iso_week()` resolves ISOWeek and `$rec->is_readonly` reads
// IsReadonly.
func TestFold(t *testing.T) {
	t.Parallel()

	t.Run("method", func(t *testing.T) {
		date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		for _, name := range []string{"unix", "UNIX", "u_nix"} {
			out, err := runGlobals(t, map[string]any{"date": date}, `<?php echo $date->`+name+`();`)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if out != "1767225600" {
				t.Errorf("%s = %q, want the Unix second", name, out)
			}
		}
	})

	t.Run("field", func(t *testing.T) {
		type record struct {
			Value      string
			IsReadonly bool
		}
		rec := record{Value: "text", IsReadonly: true}
		for _, tc := range []struct {
			name string
			src  string
			want string
		}{
			{"value", `echo $rec->value;`, "text"},
			{"VALUE", `echo $rec->VALUE;`, "text"},
			{"is_readonly", `echo $rec->is_readonly ? "true" : "false";`, "true"},
		} {
			out, err := runGlobals(t, map[string]any{"rec": rec}, `<?php `+tc.src)
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if out != tc.want {
				t.Errorf("$rec->%s = %q, want %q", tc.name, out, tc.want)
			}
		}
	})
}
