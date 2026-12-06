package core_test

import (
	"testing"
)

// TestStringCase covers the ASCII folds and the ucwords separator rule.
func TestStringCase(t *testing.T) {
	t.Parallel()

	t.Run("ascii folds", func(t *testing.T) {
		for _, test := range []struct {
			in    string
			lower string
			upper string
		}{
			{"Hello", "hello", "HELLO"},
			{"ÄÖÜ", "ÄÖÜ", "ÄÖÜ"},
			{"a1_Z", "a1_z", "A1_Z"},
			{"", "", ""},
		} {
			if got := callPHP(t, "strtolower", test.in); got != test.lower {
				t.Errorf("strtolower(%q) = %q, want %q", test.in, got, test.lower)
			}
			if got := callPHP(t, "strtoupper", test.in); got != test.upper {
				t.Errorf("strtoupper(%q) = %q, want %q", test.in, got, test.upper)
			}
		}
	})

	t.Run("ucwords separators", func(t *testing.T) {
		if got := callPHP(t, "ucwords", "hello big-world"); got != "Hello Big-world" {
			t.Errorf("ucwords = %q, want the default separators", got)
		}
		if got := callPHP(t, "ucwords", "hello big-world", "-"); got != "Hello big-World" {
			t.Errorf("ucwords with a named separator = %q", got)
		}
		if got := callPHP(t, "ucfirst", "étude"); got != "étude" {
			t.Errorf("ucfirst over a multi-byte first rune = %q, want it unchanged", got)
		}
		if got := callPHP(t, "lcfirst", "Hello"); got != "hello" {
			t.Errorf("lcfirst = %q, want hello", got)
		}
	})
}
