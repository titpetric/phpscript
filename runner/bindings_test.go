package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// profileTestArea is a bit no binding package registers. A test
// registering one installer under that area does not reach a runtime any other
// test mounts. The registry is process-wide and append-only: no call removes an
// entry. The area keeps it contained.
const profileTestArea rt.Profile = 1 << 62

// TestBindings covers the decision an area bit makes and the two masks a host
// reaches the registry through. A nil installer never lands, an unnamed
// binding lands in ProfileSecure, and Bindings covers every area.
func TestBindings(t *testing.T) {
	t.Run("profile binding", func(t *testing.T) {
		before := len(rt.BindingsFor(profileTestArea))

		rt.RegisterProfileBinding(profileTestArea, func(*rt.Runtime) {})
		if got := len(rt.BindingsFor(profileTestArea)); got != before+1 {
			t.Fatalf("BindingsFor(test area) returned %d installers, want %d", got, before+1)
		}
		if got := len(rt.BindingsFor(rt.ProfileSecure &^ profileTestArea)); got != len(rt.BindingsFor(rt.ProfileSecure)) {
			t.Errorf("the test area reached ProfileSecure: %d installers against %d", got, len(rt.BindingsFor(rt.ProfileSecure)))
		}

		rt.RegisterProfileBinding(profileTestArea, nil)
		if got := len(rt.BindingsFor(profileTestArea)); got != before+1 {
			t.Errorf("a nil installer was registered: %d installers, want %d", got, before+1)
		}
	})

	t.Run("register binding", func(t *testing.T) {
		secure, outside := len(rt.BindingsFor(rt.ProfileSecure)), len(rt.BindingsFor(^rt.ProfileSecure))

		rt.RegisterBinding(func(*rt.Runtime) {})
		if got := len(rt.BindingsFor(rt.ProfileSecure)); got != secure+1 {
			t.Fatalf("BindingsFor(ProfileSecure) returned %d installers, want %d", got, secure+1)
		}
		// Secure is one area and no mask over every one and BindingsFor withholds
		// the installer from every profile that does not name it.
		if got := len(rt.BindingsFor(^rt.ProfileSecure)); got != outside {
			t.Errorf("the installer reached a profile without ProfileSecure: %d installers, want %d", got, outside)
		}
	})

	t.Run("bindings for", func(t *testing.T) {
		rt.RegisterProfileBinding(profileTestArea, func(*rt.Runtime) {})

		all := len(rt.Bindings())
		area := len(rt.BindingsFor(profileTestArea))
		if area == 0 {
			t.Fatal("BindingsFor(test area) returned nothing, so nothing registered under it")
		}
		if all < area {
			t.Errorf("Bindings() returned %d installers, fewer than the %d under one area", all, area)
		}
		if got := len(rt.BindingsFor(0)); got != 0 {
			t.Errorf("BindingsFor(0) returned %d installers, want none", got)
		}
	})
}
