package vendoring_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	pkg "github.com/titpetric/phpscript/toolchain/internal/vendoring"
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
	parsed, err := pkg.Install(context.Background(), ext, srv.URL+"/acme/app.tgz?token=x")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimPrefix(srv.URL, "http://") + "/acme/app"
	if parsed.Reference != want || parsed.VCS != sumfile.VCSArchive || parsed.VCSPath != srv.URL+"/acme/app.tgz?token=x" {
		t.Fatalf("package = %+v, want reference %q", parsed, want)
	}
	if parsed.VCSRef != archive.Digest(body) {
		t.Fatalf("ref = %q, want the archive digest", parsed.VCSRef)
	}
	data, err := os.ReadFile(filepath.Join(ext, filepath.FromSlash(want), "index.php"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("index = %q, %v", data, err)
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
	first, err := pkg.Install(context.Background(), ext, url)
	if err != nil {
		t.Fatal(err)
	}
	second, err := pkg.Install(context.Background(), ext, url)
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
	_, err := pkg.Install(context.Background(), t.TempDir(), srv.URL+"/acme/app.tgz")
	if err == nil || !strings.Contains(err.Error(), "no cached body") {
		t.Fatalf("install error = %v, want the missing cache reported", err)
	}
}
