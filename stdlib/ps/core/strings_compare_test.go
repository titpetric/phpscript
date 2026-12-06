package core_test

import (
	"testing"
)

// wholeString is strcmp's default: no limit on the comparison.
const wholeString = -1

// TestStringCompare covers the comparison strcmp, strcasecmp, strncmp and
// strncasecmp share, differing only in arguments.
func TestStringCompare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		a, b  string
		limit int
		fold  bool
		want  int64
	}{
		{name: "strcmp folds nothing", a: "A", b: "a", limit: wholeString, want: -32},
		{name: "strcmp of a prefix normalises", a: "a", b: "abcdefgh", limit: wholeString, want: -1},
		{name: "strcmp against the empty string", a: "a", b: "", limit: wholeString, want: 1},
		{name: "bytes compare unsigned", a: "\xff", b: "\x01", limit: wholeString, want: 254},
		{name: "equal strings", a: "same", b: "same", limit: wholeString, want: 0},
		{name: "strcasecmp folds A-Z", a: "HELLO", b: "hello", limit: wholeString, fold: true, want: 0},
		{name: "strcasecmp reaches no accented letter", a: "\xc3\x84", b: "\xc3\xa4", limit: wholeString, fold: true, want: -32},
		{name: "strncmp stops at its limit", a: "abc", b: "abd", limit: 2, want: 0},
		{name: "strncmp past both ends still ties on length", a: "abc", b: "abd", limit: 10, want: -1},
		{name: "strncmp of nothing", a: "abc", b: "xyz", limit: 0, want: 0},
		{name: "strncasecmp stops at its limit", a: "ABCx", b: "abcY", limit: 3, fold: true, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got any
			switch {
			case tc.limit == wholeString && !tc.fold:
				got = callPHP(t, "strcmp", tc.a, tc.b)
			case tc.limit == wholeString && tc.fold:
				got = callPHP(t, "strcasecmp", tc.a, tc.b)
			case !tc.fold:
				got = callPHP(t, "strncmp", tc.a, tc.b, int64(tc.limit))
			default:
				got = callPHP(t, "strncasecmp", tc.a, tc.b, int64(tc.limit))
			}
			if got != tc.want {
				t.Errorf("%s = %v, want %d", tc.name, got, tc.want)
			}
		})
	}
}
