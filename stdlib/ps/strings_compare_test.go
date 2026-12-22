package ps_test

import (
	"testing"
)

const wholeString = -1

func TestVersionCompare(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a, b string
		want int64
	}{
		{a: "1.0", b: "1.0.0", want: -1},
		{a: "1.2", b: "1.10", want: -1},
		{a: "1.0RC1", b: "1.0", want: -1},
		{a: "1.0dev", b: "1.0alpha", want: -1},
		{a: "1.0alpha", b: "1.0-beta", want: -1},
		{a: "1.0-beta", b: "1.0-rc", want: -1},
		{a: "1.0pl1", b: "1.0", want: 1},
		{a: "1.0.0-p1", b: "1.0.0-pl1", want: 0},
		{a: "1.0.0RC1", b: "1.0.0rc1", want: 0},
		{a: "1.0_1", b: "1.0.1", want: 0},
		{a: "1.0foo", b: "1.0bar", want: -1},
		{a: "1.0bar", b: "1.0foo", want: 1},
	} {
		if got := callPHP(t, "version_compare", tc.a, tc.b); got != tc.want {
			t.Errorf("version_compare(%q, %q) = %#v, want %d", tc.a, tc.b, got, tc.want)
		}
	}
	if got := callPHP(t, "version_compare", "1.2", "1.10", "<"); got != true {
		t.Errorf("version_compare(..., \"<\") = %#v, want true", got)
	}
	if got := callPHP(t, "version_compare", "1.2", "1.10", "ne"); got != true {
		t.Errorf("version_compare(..., \"ne\") = %#v, want true", got)
	}
	got := runPHP(t, `<?php try { version_compare("1", "1", "bad"); } catch (ValueError $e) { echo $e->getMessage(); }`)
	if got != "version_compare(): Argument #3 ($operator) must be a valid comparison operator" {
		t.Errorf("invalid operator reported %q", got)
	}
}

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
