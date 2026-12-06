package testcmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

// TestRunMatrixWritesMarkdownReport covers the matrix table a -o run writes:
// one heading per folder and one runner column per built-in runtime.
func TestRunMatrixWritesMarkdownReport(t *testing.T) {
	dir := writeTree(t, map[string]string{"arrays/a.phpt": passingFixture})
	report := filepath.Join(dir, "matrix.md")

	if _, err := captureRun(t, []string{"arrays"}, pkg.Options{
		Matrix:  true,
		SkipPHP: true,
		JSON:    true,
		Output:  report,
	}); err != nil {
		t.Fatalf("run: %v", err)
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## arrays", "| arrays |", "Flat stack", "Runtime"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("report is missing %q:\n%s", want, data)
		}
	}
}
