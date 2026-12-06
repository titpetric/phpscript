package testcmd_test

import (
	"encoding/json"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

// TestRunMatrixReportsEveryRunner covers the cross-runner run without the php
// binary: one fixture reported through each built-in runtime.
func TestRunMatrixReportsEveryRunner(t *testing.T) {
	writeTree(t, map[string]string{"arrays/a.phpt": passingFixture})
	out, err := captureRun(t, []string{"arrays"}, pkg.Options{Matrix: true, SkipPHP: true, JSON: true})
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}

	var report struct {
		Total   int `json:"total"`
		Results []struct {
			Runner string `json:"runner"`
			Passed bool   `json:"passed"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if report.Total != 1 {
		t.Fatalf("total = %d, want one fixture", report.Total)
	}
	if len(report.Results) < 2 {
		t.Fatalf("results = %+v, want one per built-in runner", report.Results)
	}
	for _, result := range report.Results {
		if !result.Passed {
			t.Errorf("%s failed the fixture", result.Runner)
		}
	}
}
