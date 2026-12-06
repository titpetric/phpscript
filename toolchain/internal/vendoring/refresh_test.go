package vendoring_test

import (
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

func TestRefreshUnknownVCS(t *testing.T) {
	_, _, err := pkg.Refresh(context.Background(), t.TempDir(), sumfile.Package{Reference: "github.com/acme/app", VCS: "hg"})
	if err == nil || !strings.Contains(err.Error(), "unknown vcs") {
		t.Fatalf("refresh error = %v, want the vcs refused", err)
	}
}

func TestRefresh(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	first := packTGZ(t, map[string]string{"app-1.0.0/index.php": "one"})
	second := packTGZ(t, map[string]string{"app-1.0.0/index.php": "two"})
	var version atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tag := `"v1"`
		body := first
		if version.Load() == 1 {
			tag, body = `"v2"`, second
		}
		w.Header().Set("ETag", tag)
		if r.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	ext := t.TempDir()
	parsed, err := pkg.Install(context.Background(), ext, srv.URL+"/acme/app.tgz")
	if err != nil {
		t.Fatal(err)
	}

	unchanged, changed, err := pkg.Refresh(context.Background(), ext, parsed)
	if err != nil || changed || unchanged.VCSRef != parsed.VCSRef {
		t.Fatalf("refresh = %+v, %v, %v, want no change", unchanged, changed, err)
	}

	version.Store(1)
	updated, changed, err := pkg.Refresh(context.Background(), ext, parsed)
	if err != nil || !changed || updated.VCSRef != archive.Digest(second) {
		t.Fatalf("refresh = %+v, %v, %v, want the new archive", updated, changed, err)
	}
	data, err := os.ReadFile(filepath.Join(ext, filepath.FromSlash(parsed.Reference), "index.php"))
	if err != nil || string(data) != "two" {
		t.Fatalf("index = %q, %v", data, err)
	}
}
