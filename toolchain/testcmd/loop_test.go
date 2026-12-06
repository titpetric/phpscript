package testcmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	pkg "github.com/titpetric/phpscript/toolchain/testcmd"
)

type loopResult struct {
	Name        string `json:"name"`
	Runner      string `json:"runner"`
	Passed      bool   `json:"passed"`
	Runs        int    `json:"runs"`
	DurationNs  int64  `json:"duration_ns"`
	P50Ns       int64  `json:"p50_ns"`
	P95Ns       int64  `json:"p95_ns"`
	P99Ns       int64  `json:"p99_ns"`
	AllocsPerOp uint64 `json:"allocs_per_op"`
	BytesPerOp  uint64 `json:"bytes_per_op"`
	Failure     string `json:"failure_reason"`
}

type loopReport struct {
	Total   int          `json:"total"`
	Passed  int          `json:"passed"`
	Failed  int          `json:"failed"`
	Results []loopResult `json:"results"`
}

// loopTree writes the one fixture the loop options run and makes its directory
// the working directory.
func loopTree(t *testing.T) {
	t.Helper()
	writeTree(t, map[string]string{
		"loop.phpt": "name: loop\ndescription: loop harness fixture\n---\n<?php echo \"ok\";\n---\nok\n",
	})
}

// runLoopJSON runs the loop fixture with JSON on stdout and returns the report.
func runLoopJSON(t *testing.T, opts pkg.Options) loopReport {
	t.Helper()
	opts.JSON = true

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	errRun := pkg.Run(context.Background(), []string{"loop.phpt"}, opts)
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)
	if errRun != nil {
		t.Fatalf("run: %v\n%s", errRun, buf.String())
	}

	var report loopReport
	if err := json.Unmarshal(buf.Bytes(), &report); err != nil {
		t.Fatalf("json: %v\n%s", err, buf.String())
	}
	if len(report.Results) == 0 {
		t.Fatalf("report holds no result: %s", buf.String())
	}
	return report
}

// TestRunFixtureCount covers --count: one fixture runs N times in one result.
func TestRunFixtureCount(t *testing.T) {
	loopTree(t)
	report := runLoopJSON(t, pkg.Options{Count: 5})

	if report.Total != 1 || len(report.Results) != 1 {
		t.Fatalf("report = %+v, want one fixture", report)
	}
	result := report.Results[0]
	if result.Runs != 5 {
		t.Fatalf("Runs = %d, want 5", result.Runs)
	}
	if !result.Passed {
		t.Fatalf("fixture failed: %s", result.Failure)
	}
}

// TestRunFixtureTime covers --time: the fixture repeats until the duration
// passes and the report prints the latency percentiles it collected.
func TestRunFixtureTime(t *testing.T) {
	loopTree(t)
	const benchTime = 50 * time.Millisecond
	report := runLoopJSON(t, pkg.Options{Time: benchTime})

	result := report.Results[0]
	if result.Runs < 2 {
		t.Fatalf("Runs = %d, want at least 2 within %v", result.Runs, benchTime)
	}
	if result.DurationNs < benchTime.Nanoseconds() {
		t.Fatalf("duration = %dns, want at least %v", result.DurationNs, benchTime)
	}
	if result.P50Ns <= 0 || result.P50Ns > result.P95Ns || result.P95Ns > result.P99Ns {
		t.Fatalf("percentiles = %d/%d/%d, want p50 <= p95 <= p99 and a measured sample", result.P50Ns, result.P95Ns, result.P99Ns)
	}
}

// TestRunFixtureSingleByDefault covers a run naming neither --count nor --time:
// the fixture runs once.
func TestRunFixtureSingleByDefault(t *testing.T) {
	loopTree(t)
	report := runLoopJSON(t, pkg.Options{})

	if report.Results[0].Runs != 1 {
		t.Fatalf("Runs = %d, want 1", report.Results[0].Runs)
	}
}

// TestRunFixtureProfile covers --profile: the report prints the per-op
// allocation counters for a repeated run.
func TestRunFixtureProfile(t *testing.T) {
	loopTree(t)
	report := runLoopJSON(t, pkg.Options{Count: 3, Profile: true})

	result := report.Results[0]
	if result.AllocsPerOp == 0 || result.BytesPerOp == 0 {
		t.Fatalf("profile counters empty: allocs=%d bytes=%d", result.AllocsPerOp, result.BytesPerOp)
	}
}

// TestRunFixtureSamples covers --count with --time: the benchmark emits one
// sample per counted run, each measured for the duration.
func TestRunFixtureSamples(t *testing.T) {
	loopTree(t)
	const (
		count     = 3
		benchTime = 10 * time.Millisecond
	)
	report := runLoopJSON(t, pkg.Options{Count: count, Time: benchTime})

	if len(report.Results) != count {
		t.Fatalf("sample count = %d, want %d", len(report.Results), count)
	}
	for i, result := range report.Results {
		if result.DurationNs < benchTime.Nanoseconds() {
			t.Errorf("sample %d duration = %dns, want at least %v", i, result.DurationNs, benchTime)
		}
		if result.Runs < 1 {
			t.Errorf("sample %d operation count = %d, want at least 1", i, result.Runs)
		}
	}
}
