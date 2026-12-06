package archive_test

import (
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/archive"
)

func TestCachePaths(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body, meta, err := pkg.CachePaths("cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(body, filepath.Join("cdn.si", "acme", "app.tgz")) || !strings.HasSuffix(meta, "app.json") {
		t.Fatalf("paths = %q, %q", body, meta)
	}
}

func TestSaveBody(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body, _, err := pkg.CachePaths("cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pkg.LoadBody(body); ok {
		t.Fatal("an absent body was reported")
	}
	if err := pkg.SaveBody(body, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if data, ok := pkg.LoadBody(body); !ok || string(data) != "x" {
		t.Fatalf("body = %q, %v", data, ok)
	}
}

func TestSaveMeta(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	_, meta, err := pkg.CachePaths("cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pkg.LoadMeta(meta); ok {
		t.Fatal("an absent record was reported")
	}
	want := pkg.Meta{ETag: `"v1"`, LastModified: "Mon, 01 Jan 2024 00:00:00 GMT"}
	if err := pkg.SaveMeta(meta, want); err != nil {
		t.Fatal(err)
	}
	got, ok := pkg.LoadMeta(meta)
	if !ok || got != want {
		t.Fatalf("meta = %+v, %v", got, ok)
	}
}
