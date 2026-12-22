package tests_test

import (
	"context"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/tests"
)

func TestFixtureOptions(t *testing.T) {
	f := &tests.Fixture{
		Name:        "case",
		Description: "options",
		Path:        filepath.Join("area", "case.phpt"),
		Request: tests.FixtureRequest{
			Get:     map[string]string{"page": "2"},
			Post:    map[string]string{"name": "alice"},
			Cookie:  map[string]string{"sid": "abc"},
			Env:     map[string]string{"APP": "test"},
			Headers: map[string]string{"X-Trace": "t1"},
			Stdin:   "in",
			Body:    "raw",
			Args:    []string{"one"},
		},
		Response: tests.FixtureResponse{
			Headers: map[string]string{"Content-Type": "text/plain"},
		},
	}

	f.SetRootFS(fstest.MapFS{})
	f.SetAppRoot(filepath.Join("area", "app"), "prelude.php")
	f.SetDatabase(nil)
	f.SetMail(nil)
	f.SetCoverage(nil)
	if got := f.Coverage(); got != nil {
		t.Errorf("Coverage() = %v, want nothing", got)
	}

	if got, want := f.RootDir(), "area"; got != want {
		t.Errorf("RootDir() = %q, want %q", got, want)
	}
	f.Root = "vendor"
	if got, want := f.RootDir(), filepath.Join("area", "vendor"); got != want {
		t.Errorf("RootDir() = %q for root %q, want %q", got, f.Root, want)
	}
}

func TestParseFixture(t *testing.T) {
	t.Run("document", func(t *testing.T) {
		doc := "name: request\ndescription: request block\nrequest:\n  get:\n    page: \"2\"\n---\n<?php\necho 1;\n---\n1"
		fx, err := tests.ParseFixture([]byte(doc), "area/request.phpt")
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fx.Name, "request"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
		if got, want := fx.Expected, "1"; got != want {
			t.Errorf("Expected = %q, want %q", got, want)
		}
		if got, want := fx.Path, "area/request.phpt"; got != want {
			t.Errorf("Path = %q, want %q", got, want)
		}
		if got, want := fx.Request.Get["page"], "2"; got != want {
			t.Errorf("Request.Get[page] = %q, want %q", got, want)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		for name, doc := range map[string]string{
			"no sections": "name: case",
			"no name":     "description: case\n---\n<?php\n---\n",
			"no descr":    "name: case\n---\n<?php\n---\n",
		} {
			if _, err := tests.ParseFixture([]byte(doc), "case.phpt"); err == nil {
				t.Errorf("%s: ParseFixture answered no error", name)
			}
		}
	})

	t.Run("golden", func(t *testing.T) {
		fx := tests.ParseGolden([]byte("<?php\r\necho 1;\r\n"), []byte("1\r\n\r\n"), filepath.Join("area", "case_test.php"))
		if got, want := fx.Name, "case"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
		if got, want := fx.PHP, "<?php\necho 1;\n"; got != want {
			t.Errorf("PHP = %q, want %q", got, want)
		}
		if got, want := fx.Expected, "1"; got != want {
			t.Errorf("Expected = %q, want %q", got, want)
		}
	})
}

func TestFindFixtures(t *testing.T) {
	found, err := tests.FindFixtures([]string{t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Errorf("FindFixtures answered %d fixtures for an empty directory, want none", len(found))
	}

	found, err = tests.FindFixturesFS(fstest.MapFS{}, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Errorf("FindFixturesFS answered %d fixtures for an empty filesystem, want none", len(found))
	}

	if _, err := tests.FindFixturesFS(fstest.MapFS{}, []string{"absent"}); err == nil {
		t.Error("FindFixturesFS answered no error for a path its filesystem does not hold")
	}
}

func TestFixtureRunners(t *testing.T) {
	off := false
	var runner tests.Runner = tests.RunnerRuntime
	f := &tests.Fixture{Runner: tests.FixtureRunners{Flatstack: &off, PHP: &off}}

	if f.Runs(tests.RunnerFlatstack) {
		t.Error("Runs(flatstack) = true for a fixture that opted out")
	}
	if f.Runs(tests.RunnerPHP) {
		t.Error("Runs(php) = true for a fixture that opted out")
	}
	if !f.Runs(runner) {
		t.Error("Runs(runtime) = false; nothing opts out of the default runtime")
	}

	for _, r := range tests.Runners {
		if r == "" {
			t.Error("Runners names an empty runner")
		}
	}
}

func TestShareSources(t *testing.T) {
	a := &tests.Fixture{Path: filepath.Join("area", "a.phpt"), PHP: "<?php echo 1;"}
	b := &tests.Fixture{Path: filepath.Join("area", "b.phpt"), PHP: "<?php echo 2;"}

	tests.ShareSources([]*tests.Fixture{a, b})

	a.SetCacheScope(tests.CacheOff)
	b.SetCacheScope(tests.CacheWorker)
	if tests.CacheOff == "" || tests.CacheWorker == "" {
		t.Error("a cache scope is empty")
	}
}

func TestRunFixture(t *testing.T) {
	empty := func() *tests.Fixture {
		return &tests.Fixture{Name: "empty", Description: "empty program", Path: "empty.phpt"}
	}

	res := tests.RunFixture(t.Context(), empty())
	if !res.Passed {
		t.Fatalf("RunFixture: %s", res.FailureReason)
	}

	fx := empty()
	if res := tests.RunFixtureOn(t.Context(), fx, tests.RunnerRuntime); !res.Passed {
		t.Fatalf("RunFixtureOn(runtime): %s", res.FailureReason)
	}
	fx.Release()
}

func TestWithWorker(t *testing.T) {
	parent := context.Background()
	ctx := tests.WithWorker(parent, 3)
	if ctx == nil {
		t.Fatal("WithWorker answered no context")
	}
	if ctx == parent {
		t.Error("WithWorker answered the parent context")
	}
}

func TestReleaseGroup(t *testing.T) {
	first, err := tests.ParseFixture([]byte("name: first\ndescription: first\n---\n<?php\necho \"one\";\n---\none"), "fixtures/group/first.phpt")
	if err != nil {
		t.Fatal(err)
	}
	second, err := tests.ParseFixture([]byte("name: second\ndescription: second\n---\n<?php\necho \"two\";\n---\ntwo"), "fixtures/group/second.phpt")
	if err != nil {
		t.Fatal(err)
	}
	fixtures := []*tests.Fixture{first, second}
	tests.ShareSources(fixtures)

	for _, fx := range fixtures {
		if res := tests.RunFixtureOn(t.Context(), fx, tests.RunnerRuntime); !res.Passed {
			t.Fatalf("%s failed: %s", fx.Name, res.FailureReason)
		}
	}
	tests.ReleaseGroup(fixtures)

	// A released folder builds its caches again.
	for _, fx := range fixtures {
		if res := tests.RunFixtureOn(t.Context(), fx, tests.RunnerRuntime); !res.Passed {
			t.Fatalf("%s failed after release: %s", fx.Name, res.FailureReason)
		}
	}
}

func TestWorkerRebindsBetweenRoots(t *testing.T) {
	one := &tests.Fixture{Name: "one", Description: "one", Path: filepath.Join(t.TempDir(), "case.phpt"), PHP: `<?php echo "one";`, Expected: "one"}
	two := &tests.Fixture{Name: "two", Description: "two", Path: filepath.Join(t.TempDir(), "case.phpt"), PHP: `<?php echo "two";`, Expected: "two"}
	t.Cleanup(func() { tests.ReleaseGroup([]*tests.Fixture{one, two}) })

	ctx := tests.WithWorker(t.Context(), 17)
	for _, runner := range []tests.Runner{tests.RunnerRuntime, tests.RunnerFlatstack} {
		for _, fx := range []*tests.Fixture{one, two, one} {
			if res := tests.RunFixtureOn(ctx, fx, runner); !res.Passed {
				t.Fatalf("%s on %s failed: %s", fx.Name, runner, res.FailureReason)
			}
		}
	}
}
