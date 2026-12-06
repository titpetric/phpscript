package tests_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/runner/coverage"
	harness "github.com/titpetric/phpscript/tests"
)

// fixtureArea is one area's fixtures in discovery order, with its suite.
type fixtureArea struct {
	Name     string
	Fixtures []*harness.Fixture
	Suite    *harness.Suite
}

// loadAreas discovers the fixtures under fixtures/ and binds each area's suite.
func loadAreas(t *testing.T) []fixtureArea {
	t.Helper()

	root := os.DirFS(".")
	fixtures, err := harness.FindFixturesFS(root, []string{"fixtures/..."})
	if err != nil {
		t.Fatal(err)
	}

	index := map[string]int{}
	var areas []fixtureArea
	for _, fx := range fixtures {
		dir := path.Dir(fx.Path)
		name := path.Base(dir)
		at, ok := index[name]
		if !ok {
			suite, err := harness.LoadSuiteFS(root, dir, config.New())
			if err != nil {
				t.Fatalf("%s: %v", dir, err)
			}
			at = len(areas)
			index[name] = at
			areas = append(areas, fixtureArea{Name: name, Suite: suite})
		}
		if suite := areas[at].Suite; suite != nil {
			fx.SetDatabase(suite.Provider())
			fx.SetMail(suite.Mail())
			if include := suite.Include(); include != "" {
				fx.SetAppRoot(dir, include)
			}
		}
		areas[at].Fixtures = append(areas[at].Fixtures, fx)
	}
	return areas
}

// setupAreas runs every area's setup hook and tears it down when the test ends.
func setupAreas(t *testing.T, areas []fixtureArea) {
	t.Helper()

	suites := make([]*harness.Suite, 0, len(areas))
	for _, area := range areas {
		if area.Suite != nil {
			suites = append(suites, area.Suite)
		}
	}
	ctx := t.Context()
	if err := harness.RunSetup(ctx, suites, io.Discard); err != nil {
		t.Fatalf("suite setup: %v", err)
	}
	t.Cleanup(func() {
		if err := harness.RunTeardown(ctx, suites, io.Discard); err != nil {
			t.Errorf("suite teardown: %v", err)
		}
	})
}

// TestFixtures discovers every fixtures/<area>/*.phpt file, runs it, then
// asserts the program output (or the expected error). It also prints a summary
// table, grouped the way the fixture tree is.
func TestFixtures(t *testing.T) {
	areas := loadAreas(t)
	if len(areas) == 0 {
		t.Fatal("no fixtures discovered")
	}
	setupAreas(t, areas)

	type result struct {
		area   string
		name   string
		passed bool
	}
	var results []result

	for _, area := range areas {
		t.Run(area.Name, func(t *testing.T) {
			for _, fx := range area.Fixtures {
				passed := t.Run(fx.Name, func(t *testing.T) {
					res := harness.RunFixture(t.Context(), fx)
					if !res.Passed {
						t.Fatalf("fixture failed: %s", res.FailureReason)
					}
				})
				results = append(results, result{area.Name, fx.Name, passed})
			}
		})
	}

	// Summary table.
	t.Log("Fixture summary:")
	for _, r := range results {
		status := "PASS"
		if !r.passed {
			status = "FAIL"
		}
		t.Logf("  [%s] %s/%s", status, r.area, r.name)
	}
}

var bindingBenchmarkSink int

// BenchmarkGoBindingHTTP compares the same constructor and API calls made by a
// native Go HTTP handler and by a per-request PHP runtime. Source parsing sits
// outside the timed region; each iteration reuses one prebuilt request.
// The timed region covers recorder allocation, runtime setup, reflective
// binding dispatch, execution and response writing, where each applies.
func BenchmarkGoBindingHTTP(b *testing.B) {
	prog, err := parser.Parse(`<?php
$storage = new Storage;
$storage->set("color", "blue");
$record = $storage->get("color");
echo $storage->tenant() . ":" . $record->value;
`)
	if err != nil {
		b.Fatal(err)
	}
	sharedExprCache := runner.NewExprCache()
	flatExprCache := flatstack.NewExprCache()
	if err := flatstack.Supports(prog); err != nil {
		b.Fatalf("flatstack benchmark would fall back: %v", err)
	}

	goHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		storage, err := harness.NewStorage(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		storage.Set(r.Context(), "color", "blue")
		record, err := storage.Get(r.Context(), "color")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(storage.Tenant() + ":" + record.Value))
	})

	phpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rt := testutil.Runtime(b, w, runner.Options{})
		rt.SetExprCache(sharedExprCache)
		rt.SetContext(r.Context())
		rt.RegisterConstructor("Storage", harness.NewStorage)
		if err := rt.Run(prog); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	flatHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rt := testutil.FlatRuntime(b, w, flatstack.Options{})
		rt.SetExprCache(flatExprCache)
		rt.SetContext(r.Context())
		rt.RegisterConstructor("Storage", harness.NewStorage)
		if err := rt.Run(prog); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	request := httptest.NewRequest(http.MethodGet, "/binding", nil)
	const expected = ":blue"

	benchmarks := []struct {
		name    string
		handler http.Handler
	}{
		{name: "go_handler", handler: goHandler},
		{name: "php_vm_handler", handler: phpHandler},
		{name: "flatstack_handler", handler: flatHandler},
	}
	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			check := httptest.NewRecorder()
			benchmark.handler.ServeHTTP(check, request)
			if check.Code != http.StatusOK || check.Body.String() != expected {
				b.Fatalf("status/body = %d/%q, want %d/%q", check.Code, check.Body.String(), http.StatusOK, expected)
			}

			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				response := httptest.NewRecorder()
				benchmark.handler.ServeHTTP(response, request)
				bindingBenchmarkSink = response.Body.Len()
			}
		})
	}
}

// TestFixtureMetadata covers the frontmatter blocks a fixture describes its
// request and response with. Every request map keys on the superglobal name PHP
// expects; the response block holds only the values a run compares against.
func TestFixtureMetadata(t *testing.T) {
	t.Run("request", func(t *testing.T) {
		fx, err := harness.ParseFixture([]byte("name: request\ndescription: request block\nrequest:\n  get:\n    page: \"2\"\n  post:\n    name: alice\n  cookie:\n    sid: abc\n  env:\n    APP: test\n  headers:\n    X-Trace: t1\n  stdin: \"in\"\n  body: \"raw\"\n  args: [\"one\"]\n---\n<?php\n---\n"), "request.phpt")
		if err != nil {
			t.Fatal(err)
		}

		want := harness.FixtureRequest{
			Args:    []any{"one"},
			Get:     map[string]string{"page": "2"},
			Post:    map[string]string{"name": "alice"},
			Cookie:  map[string]string{"sid": "abc"},
			Env:     map[string]string{"APP": "test"},
			Headers: map[string]string{"X-Trace": "t1"},
			Stdin:   "in",
			Body:    "raw",
		}
		if !reflect.DeepEqual(fx.Request, want) {
			t.Errorf("Request = %+v, want %+v", fx.Request, want)
		}
	})

	t.Run("response", func(t *testing.T) {
		fx, err := harness.ParseFixture([]byte("name: response\ndescription: response block\nresponse:\n  headers:\n    Content-Type: text/plain\n---\n<?php\n---\n"), "response.phpt")
		if err != nil {
			t.Fatal(err)
		}

		want := harness.FixtureResponse{Headers: map[string]string{"Content-Type": "text/plain"}}
		if !reflect.DeepEqual(fx.Response, want) {
			t.Errorf("Response = %+v, want %+v", fx.Response, want)
		}
	})
}

// TestFixtureRoot covers the directory a fixture's includes resolve against:
// the filesystem a fixture binds, the application root holding its prelude, and
// the directory derived from its path or `root:`.
func TestFixtureRoot(t *testing.T) {
	t.Run("rootfs", func(t *testing.T) {
		fx, err := harness.ParseFixture([]byte("name: rootfs\ndescription: include root\n---\n<?php\nrequire \"helper.php\";\necho helper();\n---\nhelped"), "rootfs.phpt")
		if err != nil {
			t.Fatal(err)
		}
		fx.SetRootFS(fstest.MapFS{
			"helper.php": &fstest.MapFile{Data: []byte("<?php\nfunction helper() { return \"helped\"; }\n")},
		})

		res := harness.RunFixture(t.Context(), fx)
		if !res.Passed {
			t.Fatalf("fixture failed: %s", res.FailureReason)
		}
	})

	t.Run("approot", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "prelude.php"), []byte("<?php\nfunction prelude_tag() { return \"tagged\"; }\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		fx, err := harness.ParseFixture([]byte("name: approot\ndescription: application root prelude\n---\n<?php\necho prelude_tag();\n---\ntagged"), filepath.Join(dir, "approot.phpt"))
		if err != nil {
			t.Fatal(err)
		}
		fx.SetAppRoot(dir, "prelude.php")

		res := harness.RunFixture(t.Context(), fx)
		if !res.Passed {
			t.Fatalf("fixture failed: %s", res.FailureReason)
		}

		// The run skips an include the application lacks: the setting
		// says what to load when the tree holds it.
		fx.SetAppRoot(dir, "prelude.php", "absent.php")
		if res := harness.RunFixture(t.Context(), fx); !res.Passed {
			t.Fatalf("fixture failed with a prelude file that is not there: %s", res.FailureReason)
		}
	})

	t.Run("rootdir", func(t *testing.T) {
		for _, tc := range []struct {
			path string
			root string
			want string
		}{
			{"fixtures/area/one.phpt", "", filepath.FromSlash("fixtures/area")},
			{"fixtures/area/one.phpt", "vendor", filepath.FromSlash("fixtures/area/vendor")},
			{"one.phpt", "", "."},
		} {
			fx := &harness.Fixture{Path: filepath.FromSlash(tc.path), Root: tc.root}
			if got := fx.RootDir(); got != tc.want {
				t.Errorf("RootDir() for path %q root %q = %q, want %q", tc.path, tc.root, got, tc.want)
			}
		}
	})
}

// TestFixtureCoverage covers the collector the runtime runner reports
// statements to. Only that runner holds one: flatstack has no coverage
// support, and the php runner is a second process.
func TestFixtureCoverage(t *testing.T) {
	fx := &harness.Fixture{Name: "cover", Path: "cover.phpt"}
	if got := fx.Coverage(); got != nil {
		t.Errorf("Coverage() = %v before SetCoverage, want nothing", got)
	}

	collector := coverage.New()
	fx.SetCoverage(collector)
	if got := fx.Coverage(); got != collector {
		t.Errorf("Coverage() = %v, want the collector that was installed", got)
	}
}

// fixtureNames lists the fixture names in discovery order.
func fixtureNames(fixtures []*harness.Fixture) []string {
	names := make([]string, 0, len(fixtures))
	for _, fx := range fixtures {
		names = append(names, fx.Name)
	}
	sort.Strings(names)
	return names
}
