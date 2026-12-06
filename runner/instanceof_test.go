package runner_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestInstanceOf covers `$value instanceof Class` as class-name equality,
// compared without case as class names are everywhere else, and the class name
// a value reports. A class declaring `extends RuntimeException` is an instance
// of itself; it counts as an instance of that class alone as well, since no
// inheritance follows. An interface name matches against the list the
// declaration recorded. See docs/design.md.
func TestInstanceOf(t *testing.T) {
	t.Parallel()
	r := mustNew(t, nil, rt.Options{})
	scope := rt.NewScope()

	matches := func(t *testing.T, value, class any) bool {
		t.Helper()
		got, err := r.Eval(&model.Binary{Op: "instanceof", Left: lit(value), Right: lit(class)}, scope)
		if err != nil {
			t.Fatalf("Eval(%#v instanceof %#v): %v", value, class, err)
		}
		matches, ok := got.(bool)
		if !ok {
			t.Fatalf("instanceof answered %T, want a bool", got)
		}
		return matches
	}

	t.Run("operands", func(t *testing.T) {
		store := model.NewObject(&model.Class{Name: "Store", Implements: []string{"Reader", "Writer"}})
		derived := model.NewObject(&model.Class{Name: "AppException"})

		for _, tc := range []struct {
			name  string
			value any
			class any
			want  bool
		}{
			{"its own class", store, "Store", true},
			{"its own class, other case", store, "store", true},
			{"a leading separator", store, `\Store`, true},
			{"a declared interface", store, "Reader", true},
			{"a second declared interface", store, "Writer", true},
			{"an interface nothing declared", store, "Countable", false},
			{"a class it extends", derived, "RuntimeException", false},
			{"Throwable", derived, "Throwable", false},
			{"an integer", int64(1), "Store", false},
			{"null", nil, "Store", false},
			{"an array", model.NewArray(), "Store", false},
			{"the class held in a variable", store, "Store", true},
			{"the class taken off an instance", store, model.NewObject(store.Class), true},
			{"no class named", store, nil, false},
		} {
			if got := matches(t, tc.value, tc.class); got != tc.want {
				t.Errorf("%s: instanceof = %v, want %v", tc.name, got, tc.want)
			}
		}
	})

	t.Run("class names", func(t *testing.T) {
		scopeValue := &rt.Scope{}
		for _, tc := range []struct {
			name  string
			value any
			class string
			want  bool
		}{
			{"a declared class", model.NewObject(&model.Class{Name: "Store"}), "Store", true},
			{"an instance of no class", model.NewObject(nil), "Store", false},
			{"an integer", int64(1), "int", false},
			{"a string", "Store", "Store", false},
			{"a bool", true, "bool", false},
			{"null", nil, "null", false},
			{"an array", model.NewArray(), "array", false},
			{"a callable", &rt.Callable{}, "Closure", true},
			{"a throwable", &rt.TypeError{}, "TypeError", true},
			{"a host value", scopeValue, "Scope", true},
		} {
			if got := matches(t, tc.value, tc.class); got != tc.want {
				t.Errorf("%s: instanceof %s = %v, want %v", tc.name, tc.class, got, tc.want)
			}
		}
	})

	t.Run("go type names", func(t *testing.T) {
		scopeValue := &rt.Scope{}
		for _, tc := range []struct {
			name  string
			value any
			class string
			want  bool
		}{
			{"a pointer to a struct", scopeValue, "Scope", true},
			{"a pointer to a pointer", &scopeValue, "Scope", true},
			{"a named scalar", rt.Size(1), "Size", true},
			{"an unnamed type", []string{"a"}, "string", false},
			{"nil", nil, "string", false},
		} {
			if got := matches(t, tc.value, tc.class); got != tc.want {
				t.Errorf("%s: instanceof %s = %v, want %v", tc.name, tc.class, got, tc.want)
			}
		}
	})
}
