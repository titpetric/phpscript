package core_test

import (
	"testing"
)

// The FNM_* values PHP scripts pass, registered as constants.
const (
	fnmPathname = int64(1)
	fnmNoescape = int64(2)
	fnmPeriod   = int64(4)
	fnmCasefold = int64(16)
)

// TestFnmatch pins the matcher against php, including the defaults of the
// two-argument form.
func TestFnmatch(t *testing.T) {
	t.Parallel()

	t.Run("table", func(t *testing.T) {
		tests := []struct {
			pattern string
			str     string
			flags   int64
			want    bool
		}{
			{"post_*", "post_id", 0, true},
			{"post_*", "post_title", 0, true},
			{"post_*", "author_id", 0, false},
			{"post_*", "id", 0, false},
			{"post_?d", "post_id", 0, true},
			{"post_?d", "post_xd", 0, true},

			{"*", "", 0, true},
			{"", "", 0, true},
			{"", "x", 0, false},

			{"a*b", "a/x/b", 0, true},
			{"a*b", "a/x/b", fnmPathname, false},
			{"a?b", "a/b", 0, true},
			{"a?b", "a/b", fnmPathname, false},
			{"*.txt", "a/b.txt", 0, true},
			{"*.txt", "a/b.txt", fnmPathname, false},
			{"*/*.txt", "a/b.txt", fnmPathname, true},
			{"**", "a/b", fnmPathname, false},

			{"[!a]bc", "xbc", 0, true},
			{"[!a]bc", "abc", 0, false},
			{"[^a]bc", "xbc", 0, true},
			{"[a-c]*", "b1", 0, true},
			{"[a-c]*", "d1", 0, false},
			{"[]]", "]", 0, true},
			{"[]a]", "a", 0, true},
			{"[a-]", "-", 0, true},
			{"[a-c-e]", "-", 0, true},
			{"[a-c-e]", "d", 0, false},

			{"[abc", "[", 0, false},
			{"[abc", "a", 0, false},
			{"[abc", "[abc", 0, true},
			{"x[", "x[", 0, true},
			{"[!]", "]", 0, false},

			{`a\*b`, "a*b", 0, true},
			{`a\*b`, "axb", 0, false},
			{`a\*b`, "a*b", fnmNoescape, false},
			{`a\\b`, `a\b`, 0, true},

			{"*x", ".ax", 0, true},
			{"*x", ".ax", fnmPeriod, false},
			{".*x", ".ax", fnmPeriod, true},
			{"*", ".a", fnmPeriod, false},
			{"?a", ".a", fnmPeriod, false},
			{"[.]a", ".a", fnmPeriod, false},

			{"POST_*", "post_id", fnmCasefold, true},
			{"post_*", "POST_ID", fnmCasefold, true},
			{"POST_*", "post_id", 0, false},

			{"*a*b*c*", "xaybzc", 0, true},
			{"*a*b*c*", "xaybz", 0, false},
			{"a**b", "ab", 0, true},
			{"a**b", "axxb", 0, true},
		}

		for _, test := range tests {
			got := callPHP(t, "fnmatch", test.pattern, test.str, test.flags)
			if got != test.want {
				t.Errorf("fnmatch(%q, %q, %d) = %v, want %v", test.pattern, test.str, test.flags, got, test.want)
			}
		}
	})

	t.Run("default flags", func(t *testing.T) {
		if got := callPHP(t, "fnmatch", "post_*", "post_id"); got != true {
			t.Error("fnmatch(post_*, post_id) = false, want true")
		}
		if got := callPHP(t, "fnmatch", "post_*", "author_id"); got != false {
			t.Error("fnmatch(post_*, author_id) = true, want false")
		}
	})
}
