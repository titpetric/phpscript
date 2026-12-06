package runner_test

import (
	"io"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestProfile covers the bit layout behind every area name: one bit per area,
// and the mask a runtime records. A runtime nobody mounted answers every area;
// a host that narrowed it answers the narrowed mask.
func TestProfile(t *testing.T) {
	t.Parallel()

	t.Run("bits", func(t *testing.T) {
		if rt.ProfileSecure == rt.ProfileExec {
			t.Fatalf("ProfileSecure and ProfileExec are the same bit, %b", rt.ProfileSecure)
		}
		if rt.ProfileSecure&rt.ProfileExec != 0 {
			t.Errorf("ProfileSecure&ProfileExec = %b, want 0", rt.ProfileSecure&rt.ProfileExec)
		}

		both := rt.ProfileSecure | rt.ProfileExec
		for _, area := range []rt.Profile{rt.ProfileSecure, rt.ProfileExec} {
			if both&area == 0 {
				t.Errorf("(ProfileSecure|ProfileExec)&%b = 0, want the area", area)
			}
			if ^rt.Profile(0)&area == 0 {
				t.Errorf("every area &%b = 0, want the area", area)
			}
		}
	})

	t.Run("runtime mask", func(t *testing.T) {
		r := mustNew(t, io.Discard, rt.Options{})
		if r.Profile()&rt.ProfileExec == 0 {
			t.Errorf("a fresh runtime answers %b for Exec, want the area", r.Profile())
		}

		r.SetProfile(rt.ProfileSecure)
		if got := r.Profile(); got != rt.ProfileSecure {
			t.Errorf("Profile() = %b, want %b", got, rt.ProfileSecure)
		}
		if r.Profile()&rt.ProfileExec != 0 {
			t.Errorf("Profile()&ProfileExec = %b after narrowing to Secure, want 0", r.Profile()&rt.ProfileExec)
		}
	})
}
