package semver_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/semver"
)

func TestLatest(t *testing.T) {
	tags := []string{"v1.0.0", "v1.10.2", "v1.9.9", "nope", "v2.0.0-rc1"}
	got, ok := pkg.Latest(tags)
	if !ok || got != "v1.10.2" {
		t.Fatalf("latest = %q, %v", got, ok)
	}
	if _, ok := pkg.Latest([]string{"main", "master"}); ok {
		t.Fatal("latest found a release among branch names")
	}
}
