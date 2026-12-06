package runner_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestScope covers the flat variable table of one frame. PHP has no block
// scoping. The enclosing function scope holds a variable introduced inside an
// if or a foreach body. A frame holds one map.
func TestScope(t *testing.T) {
	t.Parallel()
	t.Run("get set", func(t *testing.T) {
		scope := rt.NewScope()
		if _, ok := scope.Get("rows"); ok {
			t.Error(`Get("rows") = true on a fresh scope`)
		}

		scope.Set("rows", int64(3))
		value, ok := scope.Get("rows")
		if !ok {
			t.Fatal(`Get("rows") = false after Set`)
		}
		if value != int64(3) {
			t.Errorf(`Get("rows") = %#v, want 3`, value)
		}

		scope.Set("rows", int64(4))
		if value, _ := scope.Get("rows"); value != int64(4) {
			t.Errorf(`Get("rows") = %#v after a second Set, want 4`, value)
		}
	})

	t.Run("unset", func(t *testing.T) {
		scope := rt.NewScope()
		scope.Set("rows", int64(3))
		scope.Unset("rows")
		if _, ok := scope.Get("rows"); ok {
			t.Error("the name is still set after Unset")
		}
		scope.Unset("never-set")
	})

	t.Run("defer", func(t *testing.T) {
		scope := rt.NewScope()
		scope.Defer(func() {})
		scope.Defer(func() {})
	})

	t.Run("defined vars", func(t *testing.T) {
		scope := rt.NewScope()
		scope.Set("rows", int64(3))
		scope.Set("this", "receiver")
		scope.Set("__FILE__", "/app/index.php")

		want := map[string]any{"rows": int64(3)}
		if got := scope.DefinedVars(); !reflect.DeepEqual(got, want) {
			t.Errorf("DefinedVars() = %#v, want %#v", got, want)
		}
	})
}

// TestScopeFromContext covers the frame a registered Go free function reads
// from the injected context. compact() and get_defined_vars() reach
// caller-local variables from a binding through the context.
func TestScopeFromContext(t *testing.T) {
	t.Parallel()
	if _, ok := rt.ScopeFromContext(context.Background()); ok {
		t.Error("ScopeFromContext() = true on a context carrying no frame")
	}

	out, err := runGlobalsWith(t, nil, func(r *rt.Runtime) {
		r.RegisterFunc("frame_probe", func(ctx context.Context) any {
			scope, ok := rt.ScopeFromContext(ctx)
			if !ok {
				return "none"
			}
			value, _ := scope.Get("rows")
			return value
		})
	}, `<?php $rows = 3; echo frame_probe();`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if want := "3"; out != want {
		t.Errorf("the binding read %q, want %q", out, want)
	}
}

// TestEnvFromContext covers the request-scoped environment a registered Go
// callable reads from the injected context. A virtual host declares its
// variables. getenv() inside a site reads that map. The operator's process
// environment stays hidden.
func TestEnvFromContext(t *testing.T) {
	t.Parallel()
	if _, ok := rt.EnvFromContext(context.Background()); ok {
		t.Error("EnvFromContext() = true on a context carrying no environment")
	}

	var out strings.Builder
	r := mustNew(t, &out, rt.Options{Env: []string{"APP_ENV=testing"}})
	want := r.Env
	if want["APP_ENV"] != "testing" {
		t.Fatalf("Env = %#v, want APP_ENV=testing in it", want)
	}
	r.RegisterFunc("env_probe", func(ctx context.Context) string {
		env, ok := rt.EnvFromContext(ctx)
		if !ok {
			return "none"
		}
		return env["APP_ENV"]
	})
	program, err := r.Load(`<?php echo env_probe();`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := out.String(); got != "testing" {
		t.Errorf("the binding read %q, want %q", got, "testing")
	}
}
