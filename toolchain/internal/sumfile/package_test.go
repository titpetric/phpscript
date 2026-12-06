package sumfile_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func TestPackage_Key(t *testing.T) {
	first := pkg.Package{Reference: "github.com/acme/app", VCSPath: "code"}
	same := pkg.Package{Reference: "github.com/acme/app", VCSPath: "code", VCSRef: "v1.0.0"}
	other := pkg.Package{Reference: "github.com/acme/app", VCSPath: "."}
	if first.Key() != same.Key() {
		t.Fatal("the same reference and path keyed differently")
	}
	if first.Key() == other.Key() {
		t.Fatal("two paths keyed the same")
	}
}
