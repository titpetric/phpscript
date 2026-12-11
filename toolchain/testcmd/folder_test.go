package testcmd_test

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

func captureRun(t *testing.T, args []string, opts pkg.Options) (string, error) {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	errRun := pkg.Run(context.Background(), args, opts)
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	return buf.String(), errRun
}

func TestRunFolderSummary(t *testing.T) {
	writeTree(t, map[string]string{
		"arrays/a.phpt": passingFixture,
		"arrays/b.phpt": strings.Replace(passingFixture, "name: passes", "name: passes too", 1),
	})
	out, err := captureRun(t, []string{"arrays"}, pkg.Options{})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	for _, want := range []string{"| Path ", "| arrays ", "Test summary: 2 passed"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
}
