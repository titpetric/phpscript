package core_test

import (
	"testing"
)

// TestTrim covers the three trims and the character-list range spelling.
func TestTrim(t *testing.T) {
	t.Parallel()

	t.Run("sides", func(t *testing.T) {
		if got := callPHP(t, "trim", "  x\t\n"); got != "x" {
			t.Errorf("trim = %q, want x", got)
		}
		if got := callPHP(t, "ltrim", "  x  "); got != "x  " {
			t.Errorf("ltrim = %q, want the right side kept", got)
		}
		if got := callPHP(t, "rtrim", "  x  "); got != "  x" {
			t.Errorf("rtrim = %q, want the left side kept", got)
		}
		if got := callPHP(t, "trim", "xxhelloxx", "x"); got != "hello" {
			t.Errorf("trim with a named list = %q, want hello", got)
		}
		if got := callPHP(t, "trim", "x\x00"); got != "x" {
			t.Errorf("trim of a trailing NUL = %q, want x", got)
		}
	})

	t.Run("char mask ranges", func(t *testing.T) {
		if got := callPHP(t, "trim", "abcde", "a..e"); got != "" {
			t.Errorf("trim with a range = %q, want the whole string stripped", got)
		}
		if got := callPHP(t, "trim", "fabcde", "a..e"); got != "f" {
			t.Errorf("trim with a range = %q, want f", got)
		}
		if got := callPHP(t, "trim", "a.b", "a."); got != "b" {
			t.Errorf("trim with a short list = %q, want b", got)
		}
		if got := callPHP(t, "trim", "cabd", "a."); got != "cabd" {
			t.Errorf("trim with a short list = %q, want it unchanged", got)
		}
	})
}
