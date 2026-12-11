package tests_test

import (
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

func TestShareSources(t *testing.T) {
	helper, err := harness.ParseFixture([]byte("name: helper\ndescription: shared source\n---\n<?php\nfunction shared_value() { return \"shared\"; }\n---\n"), "fixtures/shared/helper.phpt")
	if err != nil {
		t.Fatal(err)
	}
	caller, err := harness.ParseFixture([]byte("name: caller\ndescription: includes a shared source\n---\n<?php\nrequire \"fixtures/shared/helper.phpt.php\";\necho shared_value();\n---\nshared"), "fixtures/shared/caller.phpt")
	if err != nil {
		t.Fatal(err)
	}

	harness.ShareSources([]*harness.Fixture{helper, caller})

	res := harness.RunFixtureOn(t.Context(), caller, harness.RunnerRuntime)
	if !res.Passed {
		t.Fatalf("fixture failed: %s", res.FailureReason)
	}
}

func TestRunnerKind(t *testing.T) {
	var runner harness.Runner = harness.RunnerRuntime
	if runner != harness.RunnerRuntime {
		t.Fatalf("Runner = %q, want %q", runner, harness.RunnerRuntime)
	}
	found := false
	for _, r := range harness.Runners {
		if r == runner {
			found = true
		}
	}
	if !found {
		t.Fatalf("Runners does not list %q", runner)
	}
}
