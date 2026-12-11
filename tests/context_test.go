package tests_test

import (
	"context"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

func TestWithWorker(t *testing.T) {
	type key struct{}
	parent := context.WithValue(t.Context(), key{}, "kept")
	ctx := harness.WithWorker(parent, 424242)
	if ctx == nil {
		t.Fatal("WithWorker returned nil")
	}
	if got := ctx.Value(key{}); got != "kept" {
		t.Fatalf("parent value = %v, want kept", got)
	}
	if other := harness.WithWorker(parent, 424243); ctx == other {
		t.Fatal("WithWorker returned the parent unchanged")
	}

	fx, err := harness.ParseFixture([]byte("name: worker\ndescription: worker-scoped cache run\n---\n<?php\necho \"worker\";\n---\nworker"), "fixtures/worker.phpt")
	if err != nil {
		t.Fatal(err)
	}
	fx.SetCacheScope(harness.CacheWorker)
	for i := 0; i < 2; i++ {
		res := harness.RunFixtureOn(harness.WithWorker(t.Context(), 424242), fx, harness.RunnerRuntime)
		if !res.Passed {
			t.Fatalf("run %d failed: %s", i, res.FailureReason)
		}
	}
}
