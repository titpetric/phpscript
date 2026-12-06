package core_test

import (
	"testing"
)

// TestStringSearch covers the position functions, the substr_count window and
// the three php 8 predicates.
func TestStringSearch(t *testing.T) {
	t.Parallel()

	t.Run("positions", func(t *testing.T) {
		for _, test := range []struct {
			name string
			got  any
			want any
		}{
			{"from an offset", callPHP(t, "strpos", "hello world", "o", int64(5)), int64(7)},
			{"from the start", callPHP(t, "strpos", "hello world", "o"), int64(4)},
			{"no match", callPHP(t, "strpos", "hello", "z"), false},
			{"folded", callPHP(t, "stripos", "HeLLo", "ll"), int64(2)},
			{"last match", callPHP(t, "strrpos", "hello world", "o"), int64(7)},
			{"last match folded", callPHP(t, "strripos", "hello wOrld", "O"), int64(7)},
			{"an offset past the end", callPHP(t, "strpos", "hello", "o", int64(9)), false},
			{"a negative offset counts back", callPHP(t, "strpos", "hello world", "o", int64(-4)), int64(7)},
		} {
			if test.got != test.want {
				t.Errorf("%s = %#v, want %#v", test.name, test.got, test.want)
			}
		}
	})

	t.Run("substr_count window", func(t *testing.T) {
		if got := callPHP(t, "substr_count", "aaa", "a"); got != int64(3) {
			t.Errorf("substr_count = %d, want 3", got)
		}
		if got := callPHP(t, "substr_count", "aaa", "a", int64(1)); got != int64(2) {
			t.Errorf("substr_count from an offset = %d, want 2", got)
		}
		if got := callPHP(t, "substr_count", "aaa", "a", int64(0), int64(2)); got != int64(2) {
			t.Errorf("substr_count over a window = %d, want 2", got)
		}
		if got := callPHP(t, "substr_count", "aaa", "aa"); got != int64(1) {
			t.Errorf("substr_count of an overlapping needle = %d, want 1", got)
		}
	})

	t.Run("contains family", func(t *testing.T) {
		if got := callPHP(t, "str_contains", "hello", "ell"); got != true {
			t.Error("str_contains answered false for a needle the haystack holds")
		}
		if got := callPHP(t, "str_starts_with", "hello", "he"); got != true {
			t.Error("str_starts_with answered false")
		}
		if got := callPHP(t, "str_ends_with", "hello", "lo"); got != true {
			t.Error("str_ends_with answered false")
		}
		for _, name := range []string{"str_contains", "str_starts_with", "str_ends_with"} {
			if got := callPHP(t, name, "hello", ""); got != true {
				t.Errorf("%s with an empty needle answered false, which php reads as present", name)
			}
		}
	})
}
