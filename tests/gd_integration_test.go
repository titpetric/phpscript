//go:build integration

package tests_test

import (
	"os"
	"path/filepath"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// TestGD runs the image fixtures kept out of the default phpscript test tree.
func TestGD(t *testing.T) {
	paths, err := filepath.Glob("integration/gd/*.phpt.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no gd fixtures found")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fx, err := harness.ParseFixture(data, path)
			if err != nil {
				t.Fatal(err)
			}
			// The fixtures kept their relative include and image paths; this
			// binds them beside the fixture rather than under the embedded tree.
			fx.SetRootFS(os.DirFS("integration/gd"))
			res := harness.RunFixtureOn(t.Context(), fx, harness.RunnerRuntime)
			if !res.Passed {
				t.Fatalf("%s: %s\ngot: %q\nwant: %q", res.Name, res.FailureReason, res.GotOutput, res.WantOutput)
			}
		})
	}
}
