package vendoring

import (
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func TestParse(t *testing.T) {
	pkg, err := Parse("github.com/acme/app/code")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Reference != "github.com/acme/app" || pkg.VCS != sumfile.VCSGit || pkg.VCSPath != "code" {
		t.Fatalf("git parse = %+v", pkg)
	}

	raw := "https://cdn.si/acme/app.tgz?token=x"
	pkg, err = Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Reference != "cdn.si/acme/app" || pkg.VCS != sumfile.VCSArchive || pkg.VCSPath != raw {
		t.Fatalf("archive parse = %+v", pkg)
	}
	for _, arg := range []string{
		"https://cdn.si/../acme/app.tgz",
		"github.com/acme/app/../../outside",
	} {
		if _, err := Parse(arg); err == nil {
			t.Errorf("Parse(%q) accepted a reference that leaves ext", arg)
		}
	}
}
