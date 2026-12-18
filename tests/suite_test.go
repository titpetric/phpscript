package tests_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/tests"
)

func writeSuite(t *testing.T, body string) string {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, tests.SuiteFile), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSuite(t *testing.T) {
	t.Run("load", func(t *testing.T) {
		dir := writeSuite(t, "test:\n  include: prelude.php\n  hooks:\n    setup: hooks/up.php\n    teardown: hooks/down.php\n  exclude:\n    - ext\n")

		suite, err := tests.LoadSuite(dir, config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if suite == nil {
			t.Fatal("LoadSuite answered nothing for a directory holding a phpscript.yml")
		}
		if suite.Dir != dir {
			t.Errorf("Dir = %q, want %q", suite.Dir, dir)
		}
		if got, want := suite.Include(), "prelude.php"; got != want {
			t.Errorf("Include() = %q, want %q", got, want)
		}
		if got, want := suite.Setup(), "hooks/up.php"; got != want {
			t.Errorf("Setup() = %q, want %q", got, want)
		}
		if got, want := suite.Teardown(), "hooks/down.php"; got != want {
			t.Errorf("Teardown() = %q, want %q", got, want)
		}
		if !suite.Excluded(filepath.Join(dir, filepath.FromSlash("ext/a.phpt"))) {
			t.Error("Excluded(ext/a.phpt) = false for a directory test.exclude names")
		}
		if suite.Excluded(filepath.Join(dir, filepath.FromSlash("tests/a.phpt"))) {
			t.Error("Excluded(tests/a.phpt) = true for a directory test.exclude does not name")
		}

		empty, err := tests.LoadSuite(t.TempDir(), config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if empty != nil {
			t.Errorf("LoadSuite answered %+v for a directory holding no phpscript.yml", empty)
		}
	})

	t.Run("fs", func(t *testing.T) {
		root := fstest.MapFS{
			"area/phpscript.yml": &fstest.MapFile{Data: []byte("test:\n  include: prelude.php\n")},
		}

		suite, err := tests.LoadSuiteFS(root, "area", config.New())
		if err != nil {
			t.Fatal(err)
		}
		if suite == nil {
			t.Fatal("LoadSuiteFS answered nothing for a directory holding a phpscript.yml")
		}
		if got, want := suite.Include(), "prelude.php"; got != want {
			t.Errorf("Include() = %q, want %q", got, want)
		}

		empty, err := tests.LoadSuiteFS(root, ".", config.New())
		if err != nil {
			t.Fatal(err)
		}
		if empty != nil {
			t.Errorf("LoadSuiteFS answered %+v for a directory holding no phpscript.yml", empty)
		}
	})

	t.Run("provider", func(t *testing.T) {
		suite, err := tests.LoadSuite(writeSuite(t, "database:\n  app: \"sqlite://:memory:\"\n"), config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		provider := suite.Provider()
		if provider == nil {
			t.Fatal("Provider() answered nothing for a suite that declared database")
		}
		if second := suite.Provider(); second != provider {
			t.Error("Provider() built a second provider; the setup hook and the fixtures must share one pool")
		}
	})

	t.Run("mail", func(t *testing.T) {
		suite, err := tests.LoadSuite(writeSuite(t, "mail:\n"), config.New(), true)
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
	})

	t.Run("absent", func(t *testing.T) {
		var absent *tests.Suite

		if got := absent.Provider(); got != nil {
			t.Errorf("Provider() = %v on a nil suite, want nothing", got)
		}
		if got := absent.Mail(); got != nil {
			t.Errorf("Mail() = %v on a nil suite, want nothing", got)
		}
		if got := absent.Include(); got != "" {
			t.Errorf("Include() = %q on a nil suite, want \"\"", got)
		}
		if got := absent.Setup(); got != "" {
			t.Errorf("Setup() = %q on a nil suite, want \"\"", got)
		}
		if got := absent.Teardown(); got != "" {
			t.Errorf("Teardown() = %q on a nil suite, want \"\"", got)
		}
		if absent.Excluded("a.phpt") {
			t.Error("a missing suite excludes nothing")
		}
	})

	t.Run("hook", func(t *testing.T) {
		suite, err := tests.LoadSuite(writeSuite(t, "test:\n  include: prelude.php\n"), config.New(), true)
		if err != nil {
			t.Fatal(err)
		}
		if err := suite.RunHook(t.Context(), "hooks/absent.php", io.Discard); err == nil {
			t.Error("RunHook answered no error for a hook that is not in the tree")
		}
	})
}

func TestSuiteHooks(t *testing.T) {
	suite, err := tests.LoadSuite(writeSuite(t, "test:\n  include: prelude.php\n"), config.New(), true)
	if err != nil {
		t.Fatal(err)
	}

	if err := tests.RunSetup(t.Context(), []*tests.Suite{suite}, io.Discard); err != nil {
		t.Errorf("RunSetup over a suite with no hook: %v", err)
	}
	if err := tests.RunTeardown(t.Context(), []*tests.Suite{suite}, io.Discard); err != nil {
		t.Errorf("RunTeardown over a suite with no hook: %v", err)
	}
}
