package tests_test

import (
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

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

func BenchmarkFixtureRunRuntime(b *testing.B) {
	fx := benchFixture(b, "fixtures/arrays/array_stack.phpt")
	defer harness.ReleaseGroup([]*harness.Fixture{fx})
	b.ReportAllocs()
	for b.Loop() {
		if res := harness.RunFixtureOn(b.Context(), fx, harness.RunnerRuntime); !res.Passed {
			b.Fatalf("fixture failed: %s", res.FailureReason)
		}
	}
}

func BenchmarkSuiteGroupRuntime(b *testing.B) {
	fixtures, err := harness.FindFixtures([]string{"fixtures/arrays"})
	if err != nil {
		b.Fatal(err)
	}
	defer harness.ReleaseGroup(fixtures)
	b.ReportAllocs()
	for b.Loop() {
		for _, fx := range fixtures {
			if res := harness.RunFixtureOn(b.Context(), fx, harness.RunnerRuntime); !res.Passed {
				b.Fatalf("%s failed: %s", fx.Name, res.FailureReason)
			}
		}
		harness.ReleaseGroup(fixtures)
	}
}
