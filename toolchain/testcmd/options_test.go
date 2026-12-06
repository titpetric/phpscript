package testcmd_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

// TestRunRejectsUnknownCache covers the --cache vocabulary: a mode nothing
// spells is a command line to correct.
func TestRunRejectsUnknownCache(t *testing.T) {
	_, err := captureRun(t, nil, pkg.Options{Cache: "process"})
	if err == nil || !strings.Contains(err.Error(), "--cache must be") {
		t.Fatalf("err = %v, want the cache mode refused", err)
	}
}
