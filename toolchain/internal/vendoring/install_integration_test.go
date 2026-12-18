//go:build integration

package vendoring_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/gitvcs"
	pkg "github.com/titpetric/phpscript/toolchain/internal/vendoring"
)

func gitCmd(t *testing.T, dir string, args ...string) string {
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

func seedLocalRepo(t *testing.T) string {
	t.Helper()
	src := t.TempDir()
	gitCmd(t, src, "init", "-q", "-b", "main")
	if err := os.MkdirAll(filepath.Join(src, "code"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "code", "file.txt"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, src, "add", ".")
	gitCmd(t, src, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-m", "one")
	return src
}

func TestInstallGitLocal(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	src := seedLocalRepo(t)
	const repo = "github.com/acme/local"
	cache, err := gitvcs.CacheDir(repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, "", "clone", "--bare", "-q", src, cache)

	ext := t.TempDir()
	parsed, err := pkg.Install(context.Background(), ext, repo+"/code")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Reference != repo || parsed.VCSPath != "code" || len(parsed.VCSRef) != 40 {
		t.Fatalf("package = %+v, want a commit", parsed)
	}
	path := filepath.Join(ext, filepath.FromSlash(repo), "code", "file.txt")
	if data, err := os.ReadFile(path); err != nil || string(data) != "one" {
		t.Fatalf("file = %q, %v", data, err)
	}

	if _, changed, err := pkg.Refresh(context.Background(), ext, parsed); err != nil || changed {
		t.Fatalf("refresh = %v, %v, want no change", changed, err)
	}

	if err := os.WriteFile(filepath.Join(src, "code", "file.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, src, "add", ".")
	gitCmd(t, src, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-m", "two")
	gitCmd(t, src, "tag", "v1.0.0")
	updated, changed, err := pkg.Refresh(context.Background(), ext, parsed)
	if err != nil || !changed || updated.VCSRef != "v1.0.0" {
		t.Fatalf("refresh = %+v, %v, %v, want v1.0.0", updated, changed, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "two" {
		t.Fatalf("file = %q, %v", data, err)
	}
}
