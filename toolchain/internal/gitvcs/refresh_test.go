package gitvcs_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/gitvcs"
)

const localRef = "github.com/acme/local"

// run executes git and returns its output, failing the test on an error.
func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// seedRepo builds a source repository and the bare cache install reads.
func seedRepo(t *testing.T, branch string) (src, cache string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	src = t.TempDir()
	run(t, src, "init", "-q", "-b", branch)
	if err := os.MkdirAll(filepath.Join(src, "code"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "code", "file.txt"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, src, "add", ".")
	run(t, src, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-m", "one")
	cache, err := pkg.CacheDir(localRef)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, "", "clone", "--bare", "-q", src, cache)
	return src, cache
}

func TestRefresh(t *testing.T) {
	src, _ := seedRepo(t, "main")
	if err := pkg.Refresh(localRef); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "code", "file.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, src, "add", ".")
	run(t, src, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-m", "two")
	run(t, src, "tag", "v2.0.0")
	if err := pkg.Refresh(localRef); err != nil {
		t.Fatal(err)
	}
	ref, _, err := pkg.Resolve(localRef)
	if err != nil || ref != "v2.0.0" {
		t.Fatalf("resolve = %q, %v, want the fetched tag", ref, err)
	}
}
