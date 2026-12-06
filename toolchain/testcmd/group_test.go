package testcmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

// TestRunGroupsFixturesByFolder covers the folder buckets a -o report prints.
func TestRunGroupsFixturesByFolder(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"arrays/a.phpt":  passingFixture,
		"strings/s.phpt": strings.Replace(passingFixture, "name: passes", "name: strings", 1),
	})
	report := filepath.Join(dir, "report.md")

	if _, err := captureRun(t, []string{"./..."}, pkg.Options{Output: report}); err != nil {
		t.Fatalf("run: %v", err)
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## arrays", "## strings"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("report is missing %q:\n%s", want, data)
		}
	}
}
