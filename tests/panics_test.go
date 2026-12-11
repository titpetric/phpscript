package tests_test

import (
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

func TestPanicBoundary(t *testing.T) {
	src := `name: panic boundary
description: a panicking binding surfaces as a catchable exception
---
<?php
try {
	host_panic_fast("x");
	echo "fast: missed";
} catch (Exception $e) {
	echo "fast: caught\n";
}
try {
	host_panic_reflect("x");
	echo "reflect: missed";
} catch (Exception $e) {
	echo "reflect: caught\n";
}
echo "still running";
---
fast: caught
reflect: caught
still running`
	fx, err := harness.ParseFixture([]byte(src), "fixtures/panics/boundary.phpt")
	if err != nil {
		t.Fatal(err)
	}

	res := harness.RunFixtureOn(t.Context(), fx, harness.RunnerRuntime)
	if !res.Passed {
		t.Fatalf("fixture failed: %s", res.FailureReason)
	}
}
