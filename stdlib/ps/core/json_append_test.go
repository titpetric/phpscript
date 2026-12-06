package core_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/ps/core"
)

// TestAppendJSON covers the exported appender: it keeps the prefix and writes the document.
func TestAppendJSON(t *testing.T) {
	t.Parallel()
	buf, err := core.AppendJSON([]byte("prefix:"), map[string]any{"a": int64(1)})
	if err != nil {
		t.Fatalf("AppendJSON: %v", err)
	}
	if got, want := string(buf), `prefix:{"a":1}`; got != want {
		t.Errorf("AppendJSON = %q, want %q", got, want)
	}
}
