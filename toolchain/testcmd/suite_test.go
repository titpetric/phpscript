package testcmd_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/toolchain/testcmd"
)

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	tmp := t.TempDir()
	for name, content := range files {
		p := filepath.Join(tmp, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(tmp)
	return tmp
}

const passingFixture = `name: passes
description: A fixture that asserts nothing about a suite.
---
<?php echo "ok";
---
ok
`

func TestSuiteIncludeIsAPreludeWithoutTheFlag(t *testing.T) {
	writeTree(t, map[string]string{
		"phpscript.yml":   "test:\n  include: bootstrap.php\n",
		"bootstrap.php":   "<?php\n\nfunction app_name()\n{\n\treturn \"acme\";\n}\n",
		"suite/name.phpt": "name: prelude\ndescription: The suite's own file named the prelude.\n---\n<?php echo app_name();\n---\nacme\n",
	})

	if err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()}); err != nil {
		t.Fatalf("run: %v", err)
	}
}

func TestSuiteHooksRunOncePerSession(t *testing.T) {
	tmp := writeTree(t, map[string]string{
		"suite/phpscript.yml": "test:\n  hooks:\n    setup: setup.php\n    teardown: teardown.php\n",
		"suite/setup.php":     "<?php file_put_contents(\"log.txt\", \"setup\\n\", FILE_APPEND);\n",
		"suite/teardown.php":  "<?php file_put_contents(\"log.txt\", \"teardown\\n\", FILE_APPEND);\n",
		"suite/a.phpt":        passingFixture,
		"suite/b.phpt":        strings.Replace(passingFixture, "name: passes", "name: passes too", 1),
	})

	if err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()}); err != nil {
		t.Fatalf("run: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(tmp, "suite", "log.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "setup\nteardown\n"; string(got) != want {
		t.Fatalf("hook log:\n got: %q\nwant: %q", got, want)
	}
}

func TestSuiteTeardownRunsAfterAFailure(t *testing.T) {
	tmp := writeTree(t, map[string]string{
		"suite/phpscript.yml": "test:\n  hooks:\n    teardown: teardown.php\n",
		"suite/teardown.php":  "<?php file_put_contents(\"log.txt\", \"teardown\\n\");\n",
		"suite/fail.phpt":     "name: fails\ndescription: A fixture whose expected output is not what it prints.\n---\n<?php echo \"no\";\n---\nyes\n",
	})

	err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()})
	if err == nil {
		t.Fatal("want the fixture failure reported")
	}
	if !strings.Contains(err.Error(), "fixture(s) failed") {
		t.Fatalf("want the fixture failure, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "suite", "log.txt")); err != nil {
		t.Fatalf("teardown did not run: %v", err)
	}
}

func TestSuiteSetupFailureStopsTheRun(t *testing.T) {
	tmp := writeTree(t, map[string]string{
		"suite/phpscript.yml": "test:\n  hooks:\n    setup: setup.php\n",
		"suite/setup.php":     "<?php throw new Exception(\"schema is not there\");\n",
		"suite/a.phpt":        strings.Replace(passingFixture, "echo \"ok\"", "file_put_contents(\"ran.txt\", \"x\"); echo \"ok\"", 1),
	})

	err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()})
	if err == nil {
		t.Fatal("want the setup failure reported")
	}
	for _, want := range []string{"test setup", "setup.php", "schema is not there"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("want %q in the error, got %v", want, err)
		}
	}
	if _, err := os.Stat(filepath.Join(tmp, "suite", "ran.txt")); err == nil {
		t.Fatal("a fixture ran after the setup failed")
	}
}

func TestSuiteEnvIsTheOnlyConnectionsBelowIt(t *testing.T) {
	writeTree(t, map[string]string{
		"suite/phpscript.yml": "env:\n  - \"PLATFORM_DB_AREA=sqlite://:memory:\"\n",
		"suite/named.phpt": `name: the suite's own connection
runner:
  php: false
description: The connection the folder configured opens, and one it did not is refused.
---
<?php

$db = new Database("area");
$db->query("create table t (id integer primary key)");
echo "area ok\n";

try {
	new Database("sqlite_test");
} catch (Exception $e) {
	echo $e . "\n";
}
---
area ok
no configuration found for database: [sqlite_test]
`,
	})

	if err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()}); err != nil {
		t.Fatalf("run: %v", err)
	}
}

func TestSuiteBelowTheRunRootMayNotSetRunKeys(t *testing.T) {
	writeTree(t, map[string]string{
		"suite/phpscript.yml": "test:\n  parallel: 4\n",
		"suite/a.phpt":        passingFixture,
	})

	err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()})
	if err == nil {
		t.Fatal("want the run key refused")
	}
	if !strings.Contains(err.Error(), `"test.parallel" is set by the run, not by a suite`) {
		t.Fatalf("want the refusal to name the key, got %v", err)
	}
}

func TestRunSuiteSetsFlagDefaults(t *testing.T) {
	writeTree(t, map[string]string{
		"phpscript.yml": "test:\n  parallel: 4\n  cache: off\n",
		"suite/a.phpt":  passingFixture,
	})

	if err := testcmd.Run(context.Background(), []string{"suite"}, testcmd.Options{Config: config.New()}); err != nil {
		t.Fatalf("run: %v", err)
	}
}

func TestSuiteExcludeDropsFixtures(t *testing.T) {
	writeTree(t, map[string]string{
		"phpscript.yml":           "test:\n  exclude:\n    - ext\n",
		"tests/a.phpt":            passingFixture,
		"ext/dep/tests/fail.phpt": "name: fails\ndescription: A vendored fixture the suite excludes.\n---\n<?php echo \"no\";\n---\nyes\n",
	})

	if err := testcmd.Run(context.Background(), []string{"./..."}, testcmd.Options{Config: config.New()}); err != nil {
		t.Fatalf("run: %v", err)
	}
}

func TestSuiteExcludeSkipsTheSuiteBelow(t *testing.T) {
	writeTree(t, map[string]string{
		"phpscript.yml":         "test:\n  exclude:\n    - ext\n",
		"tests/a.phpt":          passingFixture,
		"ext/dep/phpscript.yml": "test:\n  hooks:\n    setup: setup.php\n",
		"ext/dep/setup.php":     "<?php throw new Exception(\"excluded suite ran\");\n",
		"ext/dep/a.phpt":        passingFixture,
	})

	if err := testcmd.Run(context.Background(), []string{"./..."}, testcmd.Options{Config: config.New()}); err != nil {
		t.Fatalf("run: %v", err)
	}
}

func TestSuiteExcludeAllLeavesNothing(t *testing.T) {
	writeTree(t, map[string]string{
		"phpscript.yml": "test:\n  exclude:\n    - tests\n",
		"tests/a.phpt":  passingFixture,
	})

	err := testcmd.Run(context.Background(), []string{"./..."}, testcmd.Options{Config: config.New()})
	if err == nil {
		t.Fatal("run passed with every fixture excluded")
	}
	if !strings.Contains(err.Error(), "no .phpt test fixtures found") {
		t.Fatalf("err = %v, want the empty selection reported", err)
	}
}
