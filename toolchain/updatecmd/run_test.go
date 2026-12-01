package updatecmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/titpetric/phpscript/cmd/phpscript/helpdocs"
	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func packTGZ(t *testing.T, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "app-1.0.0/index.php", Mode: 0o755, Typeflag: tar.TypeReg, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestNewCommand(t *testing.T) {
	command := NewCommand(nil, &flags.Options{})
	if command.Name != "update" || command.Title != Name || command.Run == nil || command.Bind == nil {
		t.Fatalf("command = %+v", command)
	}
	set := helpdocs.NewFlagSet("update")
	command.Bind(set)
	for _, name := range []string{"sum", "ext"} {
		if set.Lookup(name) == nil {
			t.Errorf("--%s is not bound", name)
		}
	}
}

func TestRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	first := packTGZ(t, "one")
	second := packTGZ(t, "two")
	var version atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tag, body := `"v1"`, first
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

	dir := t.TempDir()
	reference := strings.TrimPrefix(srv.URL, "http://") + "/acme/app"
	url := srv.URL + "/acme/app.tgz"
	sum := &sumfile.File{Packages: []sumfile.Package{{
		Reference: reference,
		VCS:       sumfile.VCSArchive,
		VCSPath:   url,
		VCSRef:    archive.Digest(first),
	}}}
	opts := Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	if err := sum.Save(opts.Sum); err != nil {
		t.Fatal(err)
	}
	if err := archive.SaveMeta(metaPath(t, reference), archive.Meta{ETag: `"v1"`}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	opts.Out = &out
	if err := Run(context.Background(), opts, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), reference+" is up to date") {
		t.Fatalf("output = %q", out.String())
	}

	version.Store(1)
	out.Reset()
	if err := Run(context.Background(), opts, []string{reference}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "updated "+reference) {
		t.Fatalf("output = %q", out.String())
	}
	if err := Run(context.Background(), opts, []string{"github.com/acme/missing"}); err == nil ||
		!strings.Contains(err.Error(), "no package") {
		t.Fatalf("unmatched reference = %v, want an error", err)
	}
	loaded, err := sumfile.Load(opts.Sum)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Packages) != 1 || loaded.Packages[0].VCSRef != archive.Digest(second) {
		t.Fatalf("sum = %+v", loaded.Packages)
	}
}

func metaPath(t *testing.T, reference string) string {
	t.Helper()
	_, meta, err := archive.CachePaths(reference)
	if err != nil {
		t.Fatal(err)
	}
	return meta
}
