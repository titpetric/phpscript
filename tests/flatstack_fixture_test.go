package tests_test

import (
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// TestFlatstackFixtures runs every fixture through the flat bytecode runtime.
// It skips a fixture the compiler rejects without falling back: a fallback
// run would test the compatibility interpreter a second time under this name.
func TestFlatstackFixtures(t *testing.T) {
	areas := loadAreas(t)
	setupAreas(t, areas)

	selected := 0
	for _, area := range areas {
		t.Run(area.Name, func(t *testing.T) {
			for _, fx := range area.Fixtures {
				if !fx.Runs(harness.RunnerFlatstack) {
					continue
				}
				selected++
				t.Run(fx.Name, func(t *testing.T) {
					res := harness.RunFixtureOn(t.Context(), fx, harness.RunnerFlatstack)
					if res.Skipped {
						t.Skip(res.FailureReason)
					}
					if !res.Passed {
						t.Fatalf("flatstack fixture failed: %s", res.FailureReason)
					}
				})
			}
		})
	}
	if selected == 0 {
		t.Fatal("no flatstack fixtures selected")
	}
}
