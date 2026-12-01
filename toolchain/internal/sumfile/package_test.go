package sumfile

import (
	"testing"
)

func TestPackage_Key(t *testing.T) {
	first := Package{Reference: "github.com/acme/app", VCSPath: "code"}
	same := Package{Reference: "github.com/acme/app", VCSPath: "code", VCSRef: "v1.0.0"}
	other := Package{Reference: "github.com/acme/app", VCSPath: "."}
	if first.Key() != same.Key() {
		t.Fatal("the same reference and path keyed differently")
	}
	if first.Key() == other.Key() {
		t.Fatal("two paths keyed the same")
	}
}
