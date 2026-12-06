package updatecmd_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/titpetric/phpscript/cmd/phpscript/helpdocs"
	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	"github.com/titpetric/phpscript/toolchain/internal/vendoring"
	pkg "github.com/titpetric/phpscript/toolchain/updatecmd"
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
	command := pkg.NewCommand(nil, &flags.Options{})
	if command.Name != "update" || command.Title != pkg.Name || command.Run == nil || command.Bind == nil {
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
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	if err := sum.Save(opts.Sum); err != nil {
		t.Fatal(err)
	}
	if err := archive.SaveMeta(metaPath(t, reference), archive.Meta{ETag: `"v1"`}); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), reference+" is up to date") {
		t.Fatalf("output = %q", out.String())
	}

	version.Store(1)
	out.Reset()
	if err := pkg.Run(context.Background(), opts, []string{reference}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "updated "+reference) {
		t.Fatalf("output = %q", out.String())
	}
	if err := pkg.Run(context.Background(), opts, []string{"github.com/acme/missing"}); err == nil ||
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

// readReferences loads the testdata case, one reference per line.
func readReferences(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/toolchain/references.txt")
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			refs = append(refs, line)
		}
	}
	if len(refs) == 0 {
		t.Fatal("the case names no reference")
	}
	return refs
}

// TestRunGit covers update over a fresh git install: both packages are up to
// date. It reaches the remotes only when the environment names them.
func TestRunGit(t *testing.T) {
	if os.Getenv("PHPScript_TEST_TOOLCHAIN") == "" {
		t.Skip("set PHPScript_TEST_TOOLCHAIN=1 to reach the remotes")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	ext := filepath.Join(dir, "ext")

	sum := &sumfile.File{}
	for _, ref := range readReferences(t) {
		entry, err := vendoring.Install(context.Background(), ext, ref)
		if err != nil {
			t.Fatalf("install %s: %v", ref, err)
		}
		sum.Add(entry)
	}
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: ext}
	if err := sum.Save(opts.Sum); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, nil); err != nil {
		t.Fatal(err)
	}
	for _, entry := range sum.Packages {
		if !strings.Contains(out.String(), entry.Reference+" is up to date") {
			t.Fatalf("output = %q, want %s up to date", out.String(), entry.Reference)
		}
	}
}

// TestRunLocal covers a local root: update fetches nothing, refreshes the
// class map over the tree, and leaves the sum entry unchanged.
func TestRunLocal(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("code", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("code", "Thing.php"), []byte("<?php\n\nnamespace App;\n\nclass Thing {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := &sumfile.File{Packages: []sumfile.Package{{Reference: "code", VCS: sumfile.VCSLocal}}}
	opts := pkg.Options{Sum: "phpscript.sum", Ext: "ext"}
	if err := sum.Save(opts.Sum); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, nil); err != nil {
		t.Fatal(err)
	}
	loaded, err := sumfile.Load(opts.Sum)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Packages) != 1 || loaded.Packages[0] != (sumfile.Package{Reference: "code", VCS: sumfile.VCSLocal}) {
		t.Fatalf("sum = %+v, want the local entry untouched", loaded.Packages)
	}
	if strings.Contains(out.String(), "up to date") {
		t.Errorf("update fetched a local root: %q", out.String())
	}

	data, err := os.ReadFile(filepath.Join(opts.Ext, "autoload.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Classes map[string]string `json:"classes"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if document.Classes["app\\thing"] != "code/Thing.php" {
		t.Fatalf("classes = %v, want the local class", document.Classes)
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
