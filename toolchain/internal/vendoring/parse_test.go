package vendoring_test

import (
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	pkg "github.com/titpetric/phpscript/toolchain/internal/vendoring"
)

func TestParse(t *testing.T) {
	parsed, err := pkg.Parse("github.com/acme/app/code")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Reference != "github.com/acme/app" || parsed.VCS != sumfile.VCSGit || parsed.VCSPath != "code" {
		t.Fatalf("git parse = %+v", parsed)
	}

	raw := "https://cdn.si/acme/app.tgz?token=x"
	parsed, err = pkg.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Reference != "cdn.si/acme/app" || parsed.VCS != sumfile.VCSArchive || parsed.VCSPath != raw {
		t.Fatalf("archive parse = %+v", parsed)
	}
	for _, arg := range []string{
		"https://cdn.si/../acme/app.tgz",
		"github.com/acme/app/../../outside",
	} {
		if _, err := pkg.Parse(arg); err == nil {
			t.Errorf("Parse(%q) accepted a reference that leaves ext", arg)
		}
	}
}
