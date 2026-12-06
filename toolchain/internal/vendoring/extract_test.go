package vendoring_test

import (
	"path/filepath"
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	pkg "github.com/titpetric/phpscript/toolchain/internal/vendoring"
)

func TestDest(t *testing.T) {
	ext := "ext"
	cases := []struct {
		pkg  sumfile.Package
		want string
	}{
		{sumfile.Package{Reference: "github.com/acme/app", VCS: sumfile.VCSGit, VCSPath: "."}, filepath.Join("ext", "github.com", "acme", "app")},
		{sumfile.Package{Reference: "github.com/acme/app", VCS: sumfile.VCSGit, VCSPath: "code/lib"}, filepath.Join("ext", "github.com", "acme", "app", "code", "lib")},
		{sumfile.Package{Reference: "cdn.si/acme/app", VCS: sumfile.VCSArchive, VCSPath: "https://cdn.si/acme/app.tgz"}, filepath.Join("ext", "cdn.si", "acme", "app")},
	}
	for _, c := range cases {
		if got := pkg.Dest(ext, c.pkg); got != c.want {
			t.Errorf("Dest(%+v) = %q, want %q", c.pkg, got, c.want)
		}
	}
}
