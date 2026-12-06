package tests_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// TestWriteReport covers both report writers over one result set:
// WriteJSONReport counts the total for a machine reader, and WriteHTMLReport
// sums the passed and failed counts into the summary line.
func TestWriteReport(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		var out strings.Builder
		results := []*harness.TestResult{
			{Name: "one", Path: "one.phpt", Passed: true, DurationMs: 3, Runner: harness.RunnerRuntime},
			{Name: "two", Path: "two.phpt", FailureReason: "output differs"},
		}
		if err := harness.WriteJSONReport(&out, results); err != nil {
			t.Fatal(err)
		}

		var report struct {
			Total   int                   `json:"total"`
			Results []*harness.TestResult `json:"results"`
		}
		if err := json.Unmarshal([]byte(out.String()), &report); err != nil {
			t.Fatalf("the report is not json: %v", err)
		}
		if report.Total != 2 {
			t.Errorf("total = %d, want 2", report.Total)
		}
		if !reflect.DeepEqual(report.Results, results) {
			t.Errorf("results = %+v, want %+v", report.Results, results)
		}
	})

	t.Run("html", func(t *testing.T) {
		var out strings.Builder
		results := []*harness.TestResult{
			{Name: "one", Path: "one.phpt", Passed: true, DurationMs: 3},
			{Name: "two", Path: "two.phpt", FailureReason: "output differs"},
			{Name: "three", Path: "three.phpt", FailureReason: "want <script>alpha</script>"},
		}
		if err := harness.WriteHTMLReport(&out, results); err != nil {
			t.Fatal(err)
		}

		html := out.String()
		for _, want := range []string{"Total: 3", "Passed: 1", "Failed: 2", "output differs", "one.phpt"} {
			if !strings.Contains(html, want) {
				t.Errorf("the report does not carry %q", want)
			}
		}
		// html/template escapes the content of a failure message. A fixture whose
		// expected output is markup cannot write tags into the report.
		if strings.Contains(html, "<script>alpha") {
			t.Error("the report carries an unescaped tag out of a failure message")
		}
		if !strings.Contains(html, "&lt;script&gt;alpha") {
			t.Error("the report does not carry the escaped failure message")
		}
	})
}
