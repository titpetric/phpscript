package ps_test

import (
	"testing"

	core "github.com/titpetric/phpscript/stdlib/ps"
)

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
