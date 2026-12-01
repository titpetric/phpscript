package gitvcs

import (
	"testing"
)

func TestResolve(t *testing.T) {
	requireRepo(t)
	ref, commit, err := Resolve(probeRepo)
	if err != nil {
		t.Fatal(err)
	}
	if ref == "" || len(commit) != 40 {
		t.Fatalf("resolve = %q, %q", ref, commit)
	}
}
