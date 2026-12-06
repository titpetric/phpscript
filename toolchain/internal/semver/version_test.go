package semver_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/semver"
)

func TestParse(t *testing.T) {
	version, ok := pkg.Parse("v1.2.3")
	if !ok || version != (pkg.Version{Major: 1, Minor: 2, Patch: 3}) {
		t.Fatalf("parse = %+v, %v", version, ok)
	}
	for _, tag := range []string{"", "1.2", "v1.2.3-rc1", "v1.x.3", "v1.2.3.4"} {
		if _, ok := pkg.Parse(tag); ok {
			t.Errorf("Parse(%q) accepted a non-release", tag)
		}
	}
}

func TestVersion_Compare(t *testing.T) {
	low := pkg.Version{Major: 1, Minor: 9, Patch: 9}
	high := pkg.Version{Major: 2, Minor: 0, Patch: 0}
	if low.Compare(high) != -1 || high.Compare(low) != 1 || low.Compare(low) != 0 {
		t.Fatal("compare is not ordered")
	}
}
