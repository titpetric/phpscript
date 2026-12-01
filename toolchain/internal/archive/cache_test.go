package archive

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCachePaths(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body, meta, err := CachePaths("cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(body, filepath.Join("cdn.si", "acme", "app.tgz")) || !strings.HasSuffix(meta, "app.json") {
		t.Fatalf("paths = %q, %q", body, meta)
	}
}

func TestSaveBody(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body, _, err := CachePaths("cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadBody(body); ok {
		t.Fatal("an absent body was reported")
	}
	if err := SaveBody(body, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if data, ok := LoadBody(body); !ok || string(data) != "x" {
		t.Fatalf("body = %q, %v", data, ok)
	}
}

func TestSaveMeta(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	_, meta, err := CachePaths("cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadMeta(meta); ok {
		t.Fatal("an absent record was reported")
	}
	want := Meta{ETag: `"v1"`, LastModified: "Mon, 01 Jan 2024 00:00:00 GMT"}
	if err := SaveMeta(meta, want); err != nil {
		t.Fatal(err)
	}
	got, ok := LoadMeta(meta)
	if !ok || got != want {
		t.Fatalf("meta = %+v, %v", got, ok)
	}
}
