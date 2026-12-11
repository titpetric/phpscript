package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestFuncSite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		site rt.FuncSite
		want string
	}{
		{rt.FuncSite{File: "/srv/app/lib.php", Line: 42}, "/srv/app/lib.php:42"},
		{rt.FuncSite{File: "/srv/app/lib.php"}, "/srv/app/lib.php"},
		{rt.FuncSite{}, "an earlier declaration"},
		{rt.FuncSite{Line: 42}, "an earlier declaration"},
	} {
		if got := tc.site.String(); got != tc.want {
			t.Errorf("FuncSite%+v.String() = %q, want %q", tc.site, got, tc.want)
		}
	}
}
