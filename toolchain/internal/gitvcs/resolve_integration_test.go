//go:build integration

package gitvcs_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/gitvcs"
)

func TestResolve(t *testing.T) {
	t.Run("tag", func(t *testing.T) {
		src, _ := seedRepo(t, "main")
		run(t, src, "tag", "v1.2.3")
		run(t, "", "-C", mustCache(t), "fetch", "-q", "--tags", "origin")
		ref, commit, err := pkg.Resolve(localRef)
		if err != nil || ref != "v1.2.3" || len(commit) != 40 {
			t.Fatalf("resolve = %q, %q, %v", ref, commit, err)
		}
	})

	t.Run("main", func(t *testing.T) {
		_, cache := seedRepo(t, "main")
		ref, commit, err := pkg.Resolve(localRef)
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
		ref, commit, err := pkg.Resolve(localRef)
		if err != nil || ref != commit || len(commit) != 40 {
			t.Fatalf("resolve = %q, %q, %v", ref, commit, err)
		}
		head := strings.TrimSpace(run(t, cache, "rev-parse", "refs/heads/master"))
		if ref != head {
			t.Fatalf("resolve = %q, want the master head %q", ref, head)
		}
	})
}

func mustCache(t *testing.T) string {
	t.Helper()
	dir, err := pkg.CacheDir(localRef)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
