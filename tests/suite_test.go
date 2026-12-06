package tests_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/config"
	harness "github.com/titpetric/phpscript/tests"
)

// writeTree lays a temporary directory down on disk from path/contents pairs,
// and answers its path. A path naming a subdirectory creates it.
func writeTree(t *testing.T, files ...string) string {
	t.Helper()

	dir := t.TempDir()
	for i := 0; i+1 < len(files); i += 2 {
		name := filepath.Join(dir, filepath.FromSlash(files[i]))
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(files[i+1]), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// writeSuite is writeTree writing the phpscript.yml a suite root configures itself with.
func writeSuite(t *testing.T, body string, files ...string) string {
	t.Helper()
	return writeTree(t, append([]string{harness.SuiteFile, body}, files...)...)
}

// TestSuite covers reading one phpscript.yml from a suite root and the state
// it holds: the directory, the settings, the keys apart from inherited keys,
// the provider and mail lookups, the prelude, the hooks, and the excluded
// directories.
func TestSuite(t *testing.T) {
	t.Run("load", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  include: prelude.php\n  hooks:\n    setup: hooks/up.php\n    teardown: hooks/down.php\n")

		suite, err := harness.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if suite == nil {
			t.Fatal("LoadSuite answered nothing for a directory holding a phpscript.yml")
		}
		if suite.Dir != dir {
			t.Errorf("Dir = %q, want %q", suite.Dir, dir)
		}
		if got := suite.Config.Test.Include; got != "prelude.php" {
			t.Errorf("Config.Test.Include = %q, want \"prelude.php\"", got)
		}
		if !config.Declares(suite.Declared, "test") {
			t.Error("Declared does not carry the test key the file named")
		}
		if config.Declares(suite.Declared, "env") {
			t.Error("Declared carries env, a key the file did not name")
		}

		empty, err := harness.LoadSuite(t.TempDir(), config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if empty != nil {
			t.Errorf("LoadSuite answered %+v for a directory holding no phpscript.yml", empty)
		}
	})

	t.Run("run keys", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  parallel: 4\n")

		if _, err := harness.LoadSuite(dir, config.New(), true); err == nil {
			t.Fatal("LoadSuite accepted test.parallel below the invocation root")
		} else if !strings.Contains(err.Error(), "test.parallel") {
			t.Errorf("error = %v, want it to name test.parallel", err)
		}

		suite, err := harness.LoadSuite(dir, config.New(), false)
		if err != nil {
			t.Fatal(err)
		}
		if got := suite.Config.Test.Parallel; got != 4 {
			t.Errorf("Config.Test.Parallel = %d for the run's own file, want 4", got)
		}
	})

	t.Run("fs", func(t *testing.T) {
		root := fstest.MapFS{
			"area/phpscript.yml": &fstest.MapFile{Data: []byte("test:\n  include: prelude.php\n")},
			"area/prelude.php":   &fstest.MapFile{Data: []byte("<?php\n")},
		}

		suite, err := harness.LoadSuiteFS(root, "area", config.New())
		if err != nil {
			t.Fatal(err)
		}
		if suite == nil {
			t.Fatal("LoadSuiteFS answered nothing for a directory holding a phpscript.yml")
		}
		if suite.Dir != "area" {
			t.Errorf("Dir = %q, want \"area\"", suite.Dir)
		}
		if got := suite.Include(); got != "prelude.php" {
			t.Errorf("Include() = %q, want \"prelude.php\"", got)
		}

		empty, err := harness.LoadSuiteFS(root, ".", config.New())
		if err != nil {
			t.Fatal(err)
		}
		if empty != nil {
			t.Errorf("LoadSuiteFS answered %+v for a directory holding no phpscript.yml", empty)
		}
	})

	t.Run("provider", func(t *testing.T) {
		declared := writeSuite(t, "env:\n  - \"PLATFORM_DB_DEFAULT=sqlite://:memory:\"\n")
		suite, err := harness.LoadSuite(declared, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		provider := suite.Provider()
		if provider == nil {
			t.Fatal("Provider() answered nothing for a suite that declared env")
		}
		if second := suite.Provider(); second != provider {
			t.Error("Provider() built a second provider; the setup hook and the fixtures must share one pool")
		}

		mapped := writeSuite(t, "database:\n  app: \"sqlite://:memory:\"\n")
		mappedSuite, err := harness.LoadSuite(mapped, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		mappedProvider := mappedSuite.Provider()
		if mappedProvider == nil {
			t.Fatal("Provider() answered nothing for a suite that declared database")
		}
		if _, err := mappedProvider.Open(t.Context(), "app"); err != nil {
			t.Errorf("Open(app) through the suite provider: %v", err)
		}

		plain := writeSuite(t, "test:\n  include: prelude.php\n")
		inherited, err := harness.LoadSuite(plain, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if got := inherited.Provider(); got != nil {
			t.Errorf("Provider() = %v for a suite that declared no env, want nothing", got)
		}

		var absent *harness.Suite
		if got := absent.Provider(); got != nil {
			t.Errorf("Provider() = %v on a nil suite, want nothing", got)
		}
	})

	t.Run("mail", func(t *testing.T) {
		declared := writeSuite(t, "mail:\n")
		suite, err := harness.LoadSuite(declared, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		provider := suite.Mail()
		if provider == nil {
			t.Fatal("Mail() answered nothing for a suite that declared the mail key")
		}
		if second := suite.Mail(); second != provider {
			t.Error("Mail() built a second provider")
		}

		plain := writeSuite(t, "test:\n  include: prelude.php\n")
		inherited, err := harness.LoadSuite(plain, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if got := inherited.Mail(); got != nil {
			t.Errorf("Mail() = %v for a suite that declared no mail block, want nothing", got)
		}

		var absent *harness.Suite
		if got := absent.Mail(); got != nil {
			t.Errorf("Mail() = %v on a nil suite, want nothing", got)
		}
	})

	t.Run("include", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  include: bootstrap.php\n")
		suite, err := harness.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if got := suite.Include(); got != "bootstrap.php" {
			t.Errorf("Include() = %q, want \"bootstrap.php\"", got)
		}

		var absent *harness.Suite
		if got := absent.Include(); got != "" {
			t.Errorf("Include() = %q on a nil suite, want \"\"", got)
		}
	})

	t.Run("setup", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  hooks:\n    setup: hooks/up.php\n")
		suite, err := harness.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if got := suite.Setup(); got != "hooks/up.php" {
			t.Errorf("Setup() = %q, want \"hooks/up.php\"", got)
		}
		if got := suite.Teardown(); got != "" {
			t.Errorf("Teardown() = %q for a file that named no teardown, want \"\"", got)
		}

		var absent *harness.Suite
		if got := absent.Setup(); got != "" {
			t.Errorf("Setup() = %q on a nil suite, want \"\"", got)
		}
	})

	t.Run("teardown", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  hooks:\n    teardown: hooks/down.php\n")
		suite, err := harness.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if got := suite.Teardown(); got != "hooks/down.php" {
			t.Errorf("Teardown() = %q, want \"hooks/down.php\"", got)
		}

		var absent *harness.Suite
		if got := absent.Teardown(); got != "" {
			t.Errorf("Teardown() = %q on a nil suite, want \"\"", got)
		}
	})

	t.Run("hook", func(t *testing.T) {
		dir := writeSuite(t,
			"test:\n  include: prelude.php\n  hooks:\n    setup: hooks/up.php\n",
			"prelude.php", "<?php\nfunction suite_tag() { return \"tagged\"; }\n",
			"hooks/up.php", "<?php\necho suite_tag() . \":\" . basename(__FILE__);\n",
		)
		suite, err := harness.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}

		var out strings.Builder
		if err := suite.RunHook(t.Context(), suite.Setup(), &out); err != nil {
			t.Fatal(err)
		}
		if got, want := out.String(), "tagged:up.php"; got != want {
			t.Errorf("hook output = %q, want %q", got, want)
		}

		if err := suite.RunHook(t.Context(), "hooks/absent.php", io.Discard); err == nil {
			t.Error("RunHook answered no error for a hook that is not in the tree")
		}
	})

	t.Run("excluded", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  exclude:\n    - ext\n    - build/generated\n")
		suite, err := harness.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}

		for _, name := range []string{"ext/acme/tests/a.phpt", "build/generated/b.phpt"} {
			if !suite.Excluded(filepath.Join(dir, filepath.FromSlash(name))) {
				t.Errorf("%s is not excluded", name)
			}
		}
		for _, name := range []string{"tests/a.phpt", "extensions/a.phpt", "build/other/a.phpt"} {
			if suite.Excluded(filepath.Join(dir, filepath.FromSlash(name))) {
				t.Errorf("%s is excluded", name)
			}
		}

		var absent *harness.Suite
		if absent.Excluded(filepath.Join(dir, "ext/a.phpt")) {
			t.Error("a missing suite excludes nothing")
		}
	})
}

// TestSuiteRunHooks covers the order the setup hooks run in and the reverse
// order the teardown hooks run in, including how a failure stops or joins the
// run.
func TestSuiteRunHooks(t *testing.T) {
	t.Run("setup", func(t *testing.T) {
		suites := []*harness.Suite{
			loadHookSuite(t, "outer", "hooks/up.php", ""),
			loadHookSuite(t, "inner", "hooks/up.php", ""),
		}

		var out strings.Builder
		if err := harness.RunSetup(t.Context(), suites, &out); err != nil {
			t.Fatal(err)
		}
		if got, want := out.String(), "outer\ninner\n"; got != want {
			t.Errorf("setup output = %q, want %q", got, want)
		}

		broken := []*harness.Suite{loadHookSuite(t, "first", "hooks/missing.php", ""), suites[1]}
		var failed strings.Builder
		err := harness.RunSetup(t.Context(), broken, &failed)
		if err == nil {
			t.Fatal("RunSetup answered no error for a hook that is not in the tree")
		}
		if !strings.Contains(err.Error(), "test setup") {
			t.Errorf("error = %v, want it to name the setup hook", err)
		}
		if failed.String() != "" {
			t.Errorf("output = %q after the first failure, want nothing", failed.String())
		}
	})

	t.Run("teardown", func(t *testing.T) {
		suites := []*harness.Suite{
			loadHookSuite(t, "outer", "", "hooks/down.php"),
			loadHookSuite(t, "inner", "", "hooks/down.php"),
		}

		var out strings.Builder
		if err := harness.RunTeardown(t.Context(), suites, &out); err != nil {
			t.Fatal(err)
		}
		if got, want := out.String(), "inner\nouter\n"; got != want {
			t.Errorf("teardown output = %q, want %q", got, want)
		}

		broken := []*harness.Suite{
			loadHookSuite(t, "a", "", "hooks/missing.php"),
			loadHookSuite(t, "b", "", "hooks/missing.php"),
		}
		err := harness.RunTeardown(t.Context(), broken, io.Discard)
		if err == nil {
			t.Fatal("RunTeardown answered no error for two hooks that are not in the tree")
		}
		if got, want := strings.Count(err.Error(), "test teardown"), 2; got != want {
			t.Errorf("the joined error names %d teardowns, want %d", got, want)
		}
	})
}

// loadHookSuite is a suite root whose hooks echo tag, for the ordering tests.
func loadHookSuite(t *testing.T, tag, setup, teardown string) *harness.Suite {
	t.Helper()

	body := "test:\n  hooks:\n"
	if setup != "" {
		body += "    setup: " + setup + "\n"
	}
	if teardown != "" {
		body += "    teardown: " + teardown + "\n"
	}

	files := []string{"hooks/up.php", "<?php\necho \"" + tag + "\\n\";\n"}
	files = append(files, "hooks/down.php", "<?php\necho \""+tag+"\\n\";\n")

	suite, err := harness.LoadSuite(writeSuite(t, body, files...), config.New(), true)
	if err != nil {
		t.Fatal(err)
	}
	return suite
}
