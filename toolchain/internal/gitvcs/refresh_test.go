package gitvcs

import (
	"os"
	"path/filepath"
	"testing"
)

const probeRepo = "github.com/titpetric/minitpl"

func requireRepo(t *testing.T) {
	t.Helper()
	if os.Getenv("PHPScript_TEST_TOOLCHAIN") == "" {
		t.Skip("set PHPScript_TEST_TOOLCHAIN=1 to reach the remotes")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	if _, err := Refresh(probeRepo); err != nil {
		t.Fatal(err)
	}
}

func TestRefresh(t *testing.T) {
	requireRepo(t)
	dir, err := CacheDir(probeRepo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); err != nil {
		t.Fatalf("cache has no HEAD: %v", err)
	}
}
