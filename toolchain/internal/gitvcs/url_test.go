package gitvcs_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/gitvcs"
)

func TestURL(t *testing.T) {
	cases := map[string]string{
		"github.com/acme/app":  "https://github.com/acme/app.git",
		"git.cdn.si/acme/app":  "ssh://git@git.cdn.si:2222/acme/app.git",
		"git.example/acme/app": "https://git.example/acme/app.git",
	}
	for repo, want := range cases {
		if got := pkg.URL(repo); got != want {
			t.Errorf("URL(%q) = %q, want %q", repo, got, want)
		}
	}
}
