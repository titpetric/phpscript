package runner_test

import (
	"io"
	"strings"
	"testing"
	"testing/fstest"

	rt "github.com/titpetric/phpscript/runner"
)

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

	r.AccountRequest(strings.Repeat("x", 4096))
	grown := r.MemoryWalk()
	if grown <= base {
		t.Errorf("MemoryWalk() = %d after accounting a 4k value, want more than the %d baseline", grown, base)
	}

	peak := r.MemoryPeak()
	if peak < grown {
		t.Errorf("MemoryPeak() = %d, below the %d the last walk measured", peak, grown)
	}

	r.Reset(io.Discard, nil)
	if got := r.MemoryPeak(); got >= peak {
		t.Errorf("MemoryPeak() = %d after a reset, want it back below the %d the last program reached", got, peak)
	}
}
