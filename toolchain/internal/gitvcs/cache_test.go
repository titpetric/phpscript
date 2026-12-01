package gitvcs

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCacheDir(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir, err := CacheDir("git.cdn.si/acme/app")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("phpscript", "vcs", "git.cdn.si", "acme", "app"); !strings.HasSuffix(dir, want) {
		t.Fatalf("cache dir = %q, want suffix %q", dir, want)
	}
}
