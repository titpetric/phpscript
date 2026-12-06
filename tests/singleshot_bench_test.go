package tests_test

import (
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// benchFixture loads one fixture by path for the single-shot benchmarks below.
func benchFixture(b *testing.B, path string) *harness.Fixture {
	b.Helper()
	fixtures, err := harness.FindFixtures([]string{path})
	if err != nil {
		b.Fatal(err)
	}
	if len(fixtures) == 1 && fixtures[0].Path == path {
		return fixtures[0]
	}
	b.Fatalf("fixture %s not found", path)
	return nil
}

// The single-shot benchmarks measure the cost of one cold `phpscript test` run
// per fixture and engine. Cache scope off builds fresh caches per iteration,
// plus a fresh runtime. An iteration is a first run, compile included. The
// parsed AST stays cached on the fixture, as it does for both engines in the
// harness.
func benchSingleShot(b *testing.B, path string, runner harness.Runner) {
	fx := benchFixture(b, path)
	fx.SetCacheScope("off")
	b.ReportAllocs()
	for b.Loop() {
		res := harness.RunFixtureOn(b.Context(), fx, runner)
		if !res.Passed {
			b.Fatalf("fixture failed: %s", res.FailureReason)
		}
	}
}

func BenchmarkSingleShotFlatstack(b *testing.B) {
	benchSingleShot(b, "fixtures/arrays/array_stack.phpt", harness.RunnerFlatstack)
}

func BenchmarkSingleShotRuntime(b *testing.B) {
	benchSingleShot(b, "fixtures/arrays/array_stack.phpt", harness.RunnerRuntime)
}
