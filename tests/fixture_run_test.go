package tests_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/runner/coverage"
	harness "github.com/titpetric/phpscript/tests"
)

func TestFixtureRelease(t *testing.T) {
	fx, err := harness.ParseFixture([]byte("name: release\ndescription: coverage survives the release\n---\n<?php\necho 1;\n---\n1"), "fixtures/release.phpt")
	if err != nil {
		t.Fatal(err)
	}
	collector := coverage.New()
	fx.SetCoverage(collector)
	if res := harness.RunFixtureOn(t.Context(), fx, harness.RunnerRuntime); !res.Passed {
		t.Fatalf("fixture failed: %s", res.FailureReason)
	}

	fx.Release()
	if blocks := collector.Blocks(); len(blocks) == 0 {
		t.Fatal("Release dropped the collected blocks")
	}
}

func TestRunFixtureOnPHP(t *testing.T) {
	if _, err := exec.LookPath("php"); err != nil {
		t.Skip("php binary is not installed")
	}
	fx, err := harness.ParseFixture([]byte("name: php\ndescription: php binary run\nstdin: \"in\"\nrequest:\n  args: [\"one\"]\n---\n<?php\necho $argv[1] . stream_get_contents(STDIN);\nexit(3);\n---\nonein"), "fixtures/php.phpt")
	if err != nil {
		t.Fatal(err)
	}
	// exit(3) picks the process status, which alone is not a failure.
	res := harness.RunFixtureOn(t.Context(), fx, harness.RunnerPHP)
	if !res.Passed {
		t.Fatalf("fixture failed: %s", res.FailureReason)
	}
	if res.Runner != harness.RunnerPHP {
		t.Errorf("runner = %q, want %q", res.Runner, harness.RunnerPHP)
	}
}

func TestRunFixtureOnPHPReportsFatal(t *testing.T) {
	if _, err := exec.LookPath("php"); err != nil {
		t.Skip("php binary is not installed")
	}
	fx, err := harness.ParseFixture([]byte("name: php fatal\ndescription: php binary failure\n---\n<?php\nthrow new Exception(\"boom\");\n---\nunreachable"), "fixtures/php_fatal.phpt")
	if err != nil {
		t.Fatal(err)
	}
	res := harness.RunFixtureOn(t.Context(), fx, harness.RunnerPHP)
	if res.Passed {
		t.Fatal("fixture passed, want the fatal error reported")
	}
	if !strings.Contains(res.FailureReason, "boom") {
		t.Errorf("failure reason = %q, want it to name the php error", res.FailureReason)
	}
	// The throwaway copy php ran is not the copy a reader has in front of them.
	if strings.Contains(res.FailureReason, ".php_fatal.") {
		t.Errorf("failure reason names the temporary script: %q", res.FailureReason)
	}
}
