package testcmd_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

// TestRunVerbosePrintsTable covers the per-fixture table -v restores.
func TestRunVerbosePrintsTable(t *testing.T) {
	writeTree(t, map[string]string{"arrays/a.phpt": passingFixture})
	out, err := captureRun(t, []string{"arrays"}, pkg.Options{Verbose: true})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{"| Test |", "| PASS |", "## Summary"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}
