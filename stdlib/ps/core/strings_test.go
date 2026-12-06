package core_test

import (
	"hash/crc32"
	"strings"
	"testing"
)

// TestStrings covers crc32 and the htmlspecialchars escaping.
func TestStrings(t *testing.T) {
	t.Parallel()

	t.Run("crc32", func(t *testing.T) {
		inputs := []string{
			"",
			"a",
			"hello world",
			strings.Repeat("phpscript", 3),
			strings.Repeat("x", 1024),
			strings.Repeat("The quick brown fox. ", 512),
			"\x00\xff\xfe binary \x01",
		}
		for _, in := range inputs {
			want := int64(crc32.ChecksumIEEE([]byte(in)))
			if got := callPHP(t, "crc32", in); got != want {
				t.Errorf("crc32(%d bytes) = %d, want %d", len(in), got, want)
			}
		}
	})

	t.Run("htmlspecialchars", func(t *testing.T) {
		got := callPHP(t, "htmlspecialchars", `<a href="x">Tom & Jerry's</a>`)
		want := `&lt;a href=&quot;x&quot;&gt;Tom &amp; Jerry&#039;s&lt;/a&gt;`
		if got != want {
			t.Errorf("htmlspecialchars = %q, want %q", got, want)
		}
	})
}
