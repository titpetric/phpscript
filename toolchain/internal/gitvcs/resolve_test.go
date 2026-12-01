package gitvcs

import (
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	t.Run("tag", func(t *testing.T) {
		src, _ := seedRepo(t, "main")
		run(t, src, "tag", "v1.2.3")
		run(t, "", "-C", mustCache(t), "fetch", "-q", "--tags", "origin")
		ref, commit, err := Resolve(localRef)
		if err != nil || ref != "v1.2.3" || len(commit) != 40 {
			t.Fatalf("resolve = %q, %q, %v", ref, commit, err)
		}
	})

	t.Run("main", func(t *testing.T) {
		_, cache := seedRepo(t, "main")
		ref, commit, err := Resolve(localRef)
		if err != nil || ref != commit || len(commit) != 40 {
			t.Fatalf("resolve = %q, %q, %v", ref, commit, err)
		}
		head := strings.TrimSpace(run(t, cache, "rev-parse", "refs/heads/main"))
		if ref != head {
			t.Fatalf("resolve = %q, want the main head %q", ref, head)
		}
	})

	t.Run("default branch", func(t *testing.T) {
		_, cache := seedRepo(t, "master")
		ref, commit, err := Resolve(localRef)
		if err != nil || ref != commit || len(commit) != 40 {
			t.Fatalf("resolve = %q, %q, %v", ref, commit, err)
		}
		head := strings.TrimSpace(run(t, cache, "rev-parse", "refs/heads/master"))
		if ref != head {
			t.Fatalf("resolve = %q, want the master head %q", ref, head)
		}
	})
}

func TestParseSymref(t *testing.T) {
	out := "ref: refs/heads/master\tHEAD\nbd382919c09777c8c880bd28ff2f3eca5dcb6091\tHEAD\n"
	branch, sha, err := parseSymref(out)
	if err != nil || branch != "master" || sha != "bd382919c09777c8c880bd28ff2f3eca5dcb6091" {
		t.Fatalf("parse = %q, %q, %v", branch, sha, err)
	}
	if _, _, err := parseSymref("nothing here"); err == nil {
		t.Fatal("a line with no branch parsed")
	}
}

func mustCache(t *testing.T) string {
	t.Helper()
	dir, err := CacheDir(localRef)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
