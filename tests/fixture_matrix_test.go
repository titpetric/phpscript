package tests_test

import (
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// TestFixtureRuns covers the states a runner opt-out holds. The default
// runtime has no field at all, because the other two columns use it as the
// baseline. The fields are pointers, which tells an absent pointer from a false
// pointer. A fixture declaring nothing about a runner runs on it.
func TestFixtureRuns(t *testing.T) {
	t.Run("fields", func(t *testing.T) {
		var absent harness.FixtureRunners
		if absent.Flatstack != nil || absent.PHP != nil {
			t.Errorf("a zero FixtureRunners = %+v, want neither field set", absent)
		}

		off := false
		fx := &harness.Fixture{Runner: harness.FixtureRunners{Flatstack: &off}}
		if fx.Runs(harness.RunnerFlatstack) {
			t.Error("Runs(flatstack) = true for a fixture that opted out")
		}
		if !fx.Runs(harness.RunnerPHP) {
			t.Error("Runs(php) = false for a fixture declaring nothing about php")
		}
		if !fx.Runs(harness.RunnerRuntime) {
			t.Error("Runs(runtime) = false; the runtime defines the expected output")
		}
	})

	t.Run("metadata", func(t *testing.T) {
		cases := []struct {
			name      string
			metadata  string
			flatstack bool
			php       bool
		}{
			{"default", "", true, true},
			{"php opted out", "runner:\n  php: false\n", true, false},
			{"flatstack opted out", "runner:\n  flatstack: false\n", false, true},
			{"both opted in", "runner:\n  flatstack: true\n  php: true\n", true, true},
			{"go runtime", "runtime: go\n", true, false},
			{"go runtime with php opted in", "runtime: go\nrunner:\n  php: true\n", true, true},
			{"go runtime through options", "options:\n  runtime: go\n", true, false},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				src := "name: metadata\ndescription: runner metadata\n" + c.metadata + "---\n<?php echo \"ok\";\n---\nok"
				fx, err := harness.ParseFixture([]byte(src), "metadata.phpt")
				if err != nil {
					t.Fatal(err)
				}
				if got := fx.Runs(harness.RunnerFlatstack); got != c.flatstack {
					t.Errorf("Runs(flatstack) = %v, want %v", got, c.flatstack)
				}
				if got := fx.Runs(harness.RunnerPHP); got != c.php {
					t.Errorf("Runs(php) = %v, want %v", got, c.php)
				}
				// The runtime defines the expected output and nothing opts out
				// of it.
				if !fx.Runs(harness.RunnerRuntime) {
					t.Error("Runs(runtime) = false, want true")
				}
			})
		}
	})
}
