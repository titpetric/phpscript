package vendoring

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/gitvcs"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func packTGZ(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Typeflag: tar.TypeReg, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestInstall(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body := packTGZ(t, map[string]string{"app-1.0.0/index.php": "hello"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v1"`)
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	ext := t.TempDir()
	pkg, err := Install(context.Background(), ext, srv.URL+"/acme/app.tgz?token=x")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimPrefix(srv.URL, "http://") + "/acme/app"
	if pkg.Reference != want || pkg.VCS != sumfile.VCSArchive || pkg.VCSPath != srv.URL+"/acme/app.tgz?token=x" {
		t.Fatalf("package = %+v, want reference %q", pkg, want)
	}
	if pkg.VCSRef != archive.Digest(body) {
		t.Fatalf("ref = %q, want the archive digest", pkg.VCSRef)
	}
	data, err := os.ReadFile(filepath.Join(ext, filepath.FromSlash(want), "index.php"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("index = %q, %v", data, err)
	}
}

func TestInstallGit(t *testing.T) {
	if os.Getenv("PHPScript_TEST_TOOLCHAIN") == "" {
		t.Skip("set PHPScript_TEST_TOOLCHAIN=1 to reach the remotes")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ext := t.TempDir()
	pkg, err := Install(context.Background(), ext, "github.com/titpetric/minitpl/code")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.VCS != sumfile.VCSGit || pkg.VCSPath != "code" || !strings.HasPrefix(pkg.VCSRef, "v") {
		t.Fatalf("package = %+v, want a release tag", pkg)
	}
	path := filepath.Join(ext, filepath.FromSlash(pkg.Reference), "code", "MiniTPL", "Compiler.php")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("vendored file: %v", err)
	}
	_, changed, err := Refresh(context.Background(), ext, pkg)
	if err != nil || changed {
		t.Fatalf("refresh = %v, %v, want no change on a fresh install", changed, err)
	}
}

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
	pkg, err := Install(context.Background(), ext, repo+"/code")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Reference != repo || pkg.VCSPath != "code" || len(pkg.VCSRef) != 40 {
		t.Fatalf("package = %+v, want a commit", pkg)
	}
	path := filepath.Join(ext, filepath.FromSlash(repo), "code", "file.txt")
	if data, err := os.ReadFile(path); err != nil || string(data) != "one" {
		t.Fatalf("file = %q, %v", data, err)
	}

	if _, changed, err := Refresh(context.Background(), ext, pkg); err != nil || changed {
		t.Fatalf("refresh = %v, %v, want no change", changed, err)
	}

	if err := os.WriteFile(filepath.Join(src, "code", "file.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, src, "add", ".")
	gitCmd(t, src, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-m", "two")
	gitCmd(t, src, "tag", "v1.0.0")
	updated, changed, err := Refresh(context.Background(), ext, pkg)
	if err != nil || !changed || updated.VCSRef != "v1.0.0" {
		t.Fatalf("refresh = %+v, %v, %v, want v1.0.0", updated, changed, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "two" {
		t.Fatalf("file = %q, %v", data, err)
	}
}

func TestInstallNotModified(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body := packTGZ(t, map[string]string{"app-1.0.0/index.php": "hello"})
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("ETag", `"v1"`)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	ext := t.TempDir()
	url := srv.URL + "/acme/app.tgz"
	first, err := Install(context.Background(), ext, url)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Install(context.Background(), ext, url)
	if err != nil || second.VCSRef != first.VCSRef {
		t.Fatalf("reinstall = %+v, %v, want the cached body", second, err)
	}
	if _, err := os.Stat(filepath.Join(ext, filepath.FromSlash(first.Reference), "index.php")); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("requests = %d, want 2", calls.Load())
	}
}

func TestInstallNotModifiedWithoutCache(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()
	_, err := Install(context.Background(), t.TempDir(), srv.URL+"/acme/app.tgz")
	if err == nil || !strings.Contains(err.Error(), "no cached body") {
		t.Fatalf("install error = %v, want the missing cache reported", err)
	}
}
