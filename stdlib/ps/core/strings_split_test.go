package core_test

import (
	"testing"
)

// TestStrReplace covers str_replace's search, replace and subject shapes.
func TestStrReplace(t *testing.T) {
	t.Parallel()
	cases := []struct {
		search, replace, subject any
		want                     string
	}{
		{"a", "b", "banana", "bbnbnb"},
		{[]string{"a", "n"}, "-", "banana", "b-----"},
		{[]string{"a", "n"}, []string{"1", "2"}, "banana", "b12121"},
		{[]string{"a", "n"}, []string{"1"}, "banana", "b111"},
		{"a", 1, "banana", "b1n1n1"},
	}
	for _, tc := range cases {
		if got := callPHP(t, "str_replace", tc.search, tc.replace, tc.subject); got != tc.want {
			t.Errorf("str_replace(%v, %v, %v) = %q, want %q", tc.search, tc.replace, tc.subject, got, tc.want)
		}
	}
}
