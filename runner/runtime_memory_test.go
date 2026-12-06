package runner_test

import (
	"io"
	"strings"
	"testing"
	"testing/fstest"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRuntime_CompiledTree covers the cost of the parsed tree, which phpinfo()
// reports and memory_limit does not charge for: every request shares the tree,
// and the tree outlives each request. The heap figure is zero until a
// precompile pass measures it. Printing 0.00 MiB across a filled cache would
// read as a measurement, not as an absent one.
func TestRuntime_CompiledTree(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{
		Precompile: true,
		RootFS: fstest.MapFS{
			"lib.php": &fstest.MapFile{Data: []byte(`<?php function helper($a) { return $a * 2; }`)},
		},
	})

	programs, expressions, heap := r.CompiledTree()
	if programs != 0 || expressions != 0 {
		t.Fatalf("CompiledTree = %d programs, %d expressions on a runtime that loaded nothing", programs, expressions)
	}
	if heap != 0 {
		t.Errorf("CompiledTree heap = %d with no precompile pass behind it, want 0", heap)
	}

	if _, err := r.LoadFile("lib.php"); err != nil {
		t.Fatal(err)
	}
	if programs, _, _ = r.CompiledTree(); programs != 1 {
		t.Errorf("CompiledTree = %d programs after one load, want 1", programs)
	}
}

// TestRuntimeMemoryReporting covers the figures memory_get_usage() and
// memory_get_peak_usage() answer with. Both come from a walk of the live roots.
// The usage is the reachable total now; the peak is the highest a walk has
// seen. An allocation made and released between two walks does not raise the
// peak, while php's allocator-level peak counts it.
func TestRuntimeMemoryReporting(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	base := r.MemoryUsage()
	if base <= 0 {
		t.Fatalf("MemoryUsage() = %d, want the baseline a runtime starts at", base)
	}
	if got := r.MemoryWalk(); got != base {
		t.Errorf("MemoryWalk() = %d against MemoryUsage()'s %d, want one figure", got, base)
	}
	if got := r.MemoryPeak(); got < base {
		t.Errorf("MemoryPeak() = %d, below the %d in use", got, base)
	}

	// A host folds the request's own cost into the baseline and the walk starts
	// from what the request already weighs.
	r.AccountRequest(strings.Repeat("x", 4096))
	grown := r.MemoryWalk()
	if grown <= base {
		t.Errorf("MemoryWalk() = %d after accounting a 4k value, want more than the %d baseline", grown, base)
	}

	// The peak is at least what the last walk saw.
	peak := r.MemoryPeak()
	if peak < grown {
		t.Errorf("MemoryPeak() = %d, below the %d the last walk measured", peak, grown)
	}

	// A reset takes it back to the baseline, because the figure belonged to the
	// program that ran: a pooled runtime reporting the previous script's peak
	// would charge it to a page that never allocated any of it.
	r.Reset(io.Discard, nil)
	if got := r.MemoryPeak(); got >= peak {
		t.Errorf("MemoryPeak() = %d after a reset, want it back below the %d the last program reached", got, peak)
	}
}
