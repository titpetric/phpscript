package runner_test

import (
	"slices"
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestAreas covers the area registry and the selection a runtime makes: the
// profile mask an area registers under, the install order, the namespace
// prefix test, Runtime\None, and the validation a host runs before it mounts.
func TestAreas(t *testing.T) {
	t.Run("register area", func(t *testing.T) {
		const area rt.Profile = 1 << 61
		rt.RegisterProfileArea(`Runtime\PS\Test\Named`, area, func(*rt.Runtime) {})
		rt.RegisterProfileArea("", area, func(*rt.Runtime) {})
		rt.RegisterProfileArea(`Runtime\PS\Test\Dropped`, area, nil)

		var names []string
		for _, a := range rt.AreasFor(area) {
			names = append(names, a.Name)
		}
		if want := []string{`Runtime\PS\Test\Named`, rt.NamespaceUnnamed}; !slices.Equal(names, want) {
			t.Fatalf("got %v, want %v", names, want)
		}
		if got := rt.AreasFor(rt.ProfileSecure &^ area); slices.ContainsFunc(got, func(a rt.Area) bool { return a.Profile == area }) {
			t.Error("the test area reached the secure profile")
		}
	})

	t.Run("overlay installs last", func(t *testing.T) {
		const area rt.Profile = 1 << 60
		rt.RegisterProfileArea(`Runtime\PX\Test\Over`, area, func(*rt.Runtime) {})
		rt.RegisterProfileArea(`Runtime\PS\Test\Under`, area, func(*rt.Runtime) {})

		got := rt.AreasFor(area)
		if len(got) != 2 || got[0].Name != `Runtime\PS\Test\Under` || got[1].Name != `Runtime\PX\Test\Over` {
			t.Fatalf("overlay not last: %v", got)
		}
	})

	t.Run("in namespace", func(t *testing.T) {
		cases := []struct {
			name      string
			namespace string
			want      bool
		}{
			{`Runtime\PS\Core\Strings`, `Runtime\PS`, true},
			{`Runtime\PS`, `Runtime\PS`, true},
			{`runtime\ps\core`, `\Runtime\PS`, true},
			{`Runtime\PSX\Other`, `Runtime\PS`, false},
			{`Runtime\PS`, `Runtime\PS\Core`, false},
			{`Runtime\PX\Dates`, `Runtime\PS`, false},
		}
		for _, tc := range cases {
			if got := rt.InNamespace(tc.name, tc.namespace); got != tc.want {
				t.Errorf("InNamespace(%q, %q) = %v, want %v", tc.name, tc.namespace, got, tc.want)
			}
		}
	})

	t.Run("select areas", func(t *testing.T) {
		all := []rt.Area{{Name: `Runtime\PS\Core\Strings`}, {Name: `Runtime\PS\Http`}, {Name: `Runtime\PX\Dates`}, {Name: `Runtime\PSX\Other`}}
		cases := []struct {
			namespaces []string
			want       int
		}{
			{nil, 4},
			{[]string{`Runtime\PS`}, 2},
			{[]string{`\runtime\px`}, 1},
			{[]string{`Runtime\PS\Core`, `Runtime\PX`}, 2},
			{[]string{`Runtime\Go`}, 0},
		}
		for _, tc := range cases {
			if got := len(rt.SelectAreas(all, tc.namespaces)); got != tc.want {
				t.Errorf("%v kept %d areas, want %d", tc.namespaces, got, tc.want)
			}
		}
	})

	t.Run("runtime areas", func(t *testing.T) {
		if got := mustNew(t, nil, rt.Options{Areas: []string{`Runtime\PS`}}).Areas(); len(got) != 1 || got[0] != `Runtime\PS` {
			t.Errorf("got %v", got)
		}
		if got := mustNew(t, nil, rt.Options{}).Areas(); len(got) != 0 {
			t.Errorf("a default runtime names areas: %v", got)
		}
	})

	t.Run("check areas", func(t *testing.T) {
		rt.RegisterArea(`Runtime\PS\Test\Checked`, func(*rt.Runtime) {})
		if err := rt.CheckAreas([]string{`Runtime\PS`, `runtime\ps\test\checked`}); err != nil {
			t.Errorf("valid names refused: %v", err)
		}
		err := rt.CheckAreas([]string{`Runtime\PS\Test\Chekced`})
		if err == nil || !strings.Contains(err.Error(), "Chekced") {
			t.Errorf("a misspelling was accepted: %v", err)
		}
		if err := rt.CheckAreas([]string{rt.NamespacePS, rt.NamespacePX, rt.NamespaceGo}); err != nil {
			t.Errorf("a root was refused: %v", err)
		}
		if rt.CheckAreas(nil) != nil {
			t.Error("an empty selection was refused")
		}
	})

	t.Run("select none", func(t *testing.T) {
		areas := []rt.Area{{Name: `Runtime\PS\Core\Strings`}, {Name: `Runtime\PS\Files`}}
		for _, list := range [][]string{{rt.NamespaceNone}, {rt.NamespacePS, `runtime\none`}} {
			if got := rt.SelectAreas(areas, list); len(got) != 0 {
				t.Errorf("%v selected %d areas, want none", list, len(got))
			}
		}
		if got := rt.SelectAreas(areas, nil); len(got) != 2 {
			t.Errorf("an empty list selected %d areas, want all", len(got))
		}
		if err := rt.CheckAreas([]string{rt.NamespaceNone}); err != nil {
			t.Errorf("Runtime\\None was refused: %v", err)
		}
	})
}
