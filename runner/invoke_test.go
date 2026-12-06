package runner_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestInvoke covers the host-call boundary a binding reaches through: argument
// coercion, context injection, a multi-value result, the PHP name on a call
// error, and a recovered panic.
func TestInvoke(t *testing.T) {
	t.Parallel()

	t.Run("coerce", func(t *testing.T) {
		r := mustNew(t, nil, rt.Options{})
		r.RegisterFunc("render", func(s string) string { return s })
		r.RegisterFunc("want_int", func(n int) int { return n })
		r.RegisterFunc("wait", func(d time.Duration) time.Duration { return d })

		if got, err := r.InvokeNamed("render", int64(65)); err != nil || got != "65" {
			t.Errorf("a string parameter read %#v, %v, want %q", got, err, "65")
		}
		if got, err := r.InvokeNamed("want_int", int64(7)); err != nil || got != int(7) {
			t.Errorf("an int parameter read %#v, %v, want 7", got, err)
		}
		if got, err := r.InvokeNamed("wait", "30m"); err != nil || got != 30*time.Minute {
			t.Errorf("a duration parameter read %#v, %v, want 30m", got, err)
		}
		if _, err := r.InvokeNamed("wait", "not a duration"); err == nil {
			t.Error("an unparseable duration was accepted")
		}
		if got, err := r.InvokeNamed("want_int", nil); err != nil || got != int(0) {
			t.Errorf("a nil for an int parameter = %#v, %v, want the zero value", got, err)
		}
		if _, err := r.InvokeNamed("want_int", model.NewArray()); err == nil {
			t.Error("an array was accepted for an int parameter")
		}
	})

	t.Run("multiple results", func(t *testing.T) {
		r := mustNew(t, nil, rt.Options{})
		r.RegisterFunc("pair", func() (int64, int64) { return 2026, 42 })
		r.RegisterFunc("one", func() string { return "one" })
		r.RegisterFunc("void", func() {})
		r.RegisterFunc("ok", func() (string, error) { return "ok", nil })
		failing := errors.New("no such table")
		r.RegisterFunc("fail", func() (string, error) { return "", failing })

		value, err := r.InvokeNamed("pair")
		if err != nil {
			t.Fatalf("a two-value return failed: %v", err)
		}
		list, ok := value.(*model.Array)
		if !ok {
			t.Fatalf("a two-value return answered %T, want an array", value)
		}
		if first, _ := list.Get(int64(0)); first != int64(2026) {
			t.Errorf("the list holds %#v first, want 2026", first)
		}
		if second, _ := list.Get(int64(1)); second != int64(42) {
			t.Errorf("the list holds %#v second, want 42", second)
		}

		if single, err := r.InvokeNamed("one"); err != nil || single != "one" {
			t.Errorf("a one-value return = (%#v, %v), want the value", single, err)
		}
		if none, err := r.InvokeNamed("void"); err != nil || none != nil {
			t.Errorf("a void return = (%#v, %v), want nothing", none, err)
		}
		if withNil, err := r.InvokeNamed("ok"); err != nil || withNil != "ok" {
			t.Errorf("a nil trailing error = (%#v, %v), want the value", withNil, err)
		}
		if _, err := r.InvokeNamed("fail"); !errors.Is(err, failing) {
			t.Errorf("a trailing error was reported as %v, want the error", err)
		}
	})

	t.Run("error names", func(t *testing.T) {
		setup := func(r *rt.Runtime) {
			r.RegisterFunc("want_one", func(int64) {})
			r.RegisterFunc("want_int", func(n int) {})
		}

		_, err := runGlobalsWith(t, nil, setup, `<?php want_one(1, 2);`)
		var count *rt.ArgumentCountError
		if !errors.As(err, &count) {
			t.Fatalf("the arity error is %T, want *ArgumentCountError", err)
		}
		if count.Name != "want_one" {
			t.Errorf("the arity error names %q, want %q", count.Name, "want_one")
		}

		_, err = runGlobalsWith(t, nil, setup, `<?php want_int("text");`)
		var mismatch *rt.TypeError
		if !errors.As(err, &mismatch) {
			t.Fatalf("the type error is %T, want *TypeError", err)
		}
		if mismatch.Name != "want_int" {
			t.Errorf("the type error names %q, want %q", mismatch.Name, "want_int")
		}
		if got, want := mismatch.Error(), "want_int(): Argument #1 must be of type int, string given"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})

	t.Run("context", func(t *testing.T) {
		out, err := runGlobalsWith(t, nil, func(r *rt.Runtime) {
			r.RegisterFunc("with_context", func(ctx context.Context, text string) string {
				if ctx == nil {
					return "none"
				}
				return text
			})
		}, `<?php echo with_context("injected");`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "injected"; out != want {
			t.Errorf("the binding answered %q, want %q", out, want)
		}
	})

	t.Run("panic", func(t *testing.T) {
		_, err := runGlobalsWith(t, nil, func(r *rt.Runtime) {
			r.RegisterFunc("panics", func() string { panic("nil map") })
		}, `<?php panics();`)
		var panicked *rt.HostPanicError
		if !errors.As(err, &panicked) {
			t.Fatalf("a host panic reached the script as %T, want a HostPanicError", err)
		}
		if panicked.Value != "nil map" {
			t.Errorf("the host panic records %v, want %q", panicked.Value, "nil map")
		}
	})
}
