package archive

import (
	"testing"
)

func TestDigest(t *testing.T) {
	empty := Digest(nil)
	if len(empty) != 64 {
		t.Fatalf("digest = %q, want 64 hex characters", empty)
	}
	if empty == Digest([]byte("x")) {
		t.Fatal("two bodies digested the same")
	}
}
