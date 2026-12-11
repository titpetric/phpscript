package modelutil_test

import (
	"testing"

	"github.com/titpetric/phpscript/modelutil"
)

func TestByRefArg(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		fallback string
		index    int
		want     bool
	}{
		{name: "preg_match", index: 2, want: true},
		{name: "preg_match", index: 1},
		{name: "preg_match_all", index: 2, want: true},
		{name: "preg_replace_callback", index: 4, want: true},
		{name: "preg_replace_callback", index: 2},
		{name: "parse_str", index: 1, want: true},
		{name: "exec", index: 2, want: true},
		{name: "exec", index: 1},
		{name: "system", index: 1, want: true},
		{name: "passthru", index: 1, want: true},
		{name: `App\preg_match`, fallback: "preg_match", index: 2, want: true},
		{name: `App\preg_match`, fallback: "preg_match", index: 0},
		{name: "strlen", index: 0},
	} {
		if got := modelutil.ByRefArg(tc.name, tc.fallback, tc.index); got != tc.want {
			t.Errorf("ByRefArg(%q, %q, %d) = %v, want %v", tc.name, tc.fallback, tc.index, got, tc.want)
		}
	}
}
