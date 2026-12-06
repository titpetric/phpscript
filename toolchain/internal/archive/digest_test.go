package archive_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/archive"
)

func TestDigest(t *testing.T) {
	empty := pkg.Digest(nil)
	if len(empty) != 64 {
		t.Fatalf("digest = %q, want 64 hex characters", empty)
	}
	if empty == pkg.Digest([]byte("x")) {
		t.Fatal("two bodies digested the same")
	}
}
