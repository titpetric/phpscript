package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestOptions covers the runtime names, the go-runtime spelling and the
// namespace each mode installs.
func TestOptions(t *testing.T) {
	t.Run("check", func(t *testing.T) {
		for _, mode := range []string{"", rt.RuntimePHPScript, "PHPScript", "go", " GO "} {
			if err := (rt.Options{Runtime: mode}).Check(); err != nil {
				t.Errorf("runtime %q: %v", mode, err)
			}
		}
		if err := (rt.Options{Runtime: "php"}).Check(); err == nil {
			t.Error("an unknown runtime passed the check")
		}
		if err := (rt.Options{Runtime: rt.RuntimeGo, Areas: []string{rt.NamespacePS}}).Check(); err == nil {
			t.Error("runtime go beside areas passed the check")
		}
	})

	t.Run("go runtime", func(t *testing.T) {
		if !(rt.Options{Runtime: "Go"}).GoRuntime() {
			t.Error("Go did not select the go runtime")
		}
		if (rt.Options{}).GoRuntime() {
			t.Error("the default selected the go runtime")
		}
		if (rt.Options{Runtime: "php"}).GoRuntime() {
			t.Error("an unknown runtime selected the go runtime")
		}
	})

	t.Run("selected areas", func(t *testing.T) {
		areas := []string{rt.NamespacePS}
		if got := (rt.Options{Areas: areas}).SelectedAreas(); len(got) != 1 || got[0] != rt.NamespacePS {
			t.Errorf("phpscript selected %v", got)
		}
		if got := (rt.Options{Runtime: rt.RuntimeGo}).SelectedAreas(); len(got) != 1 || got[0] != rt.NamespaceGo {
			t.Errorf("go selected %v", got)
		}
	})
}
