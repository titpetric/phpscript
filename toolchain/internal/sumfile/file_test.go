package sumfile_test

import (
	"os"
	"path/filepath"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func TestLoadMissing(t *testing.T) {
	file, err := pkg.Load(filepath.Join(t.TempDir(), "phpscript.sum"))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Packages) != 0 {
		t.Fatalf("packages = %v, want none", file.Packages)
	}
}

func TestFile_AddAndGet(t *testing.T) {
	file := &pkg.File{}
	pkgEntry := pkg.Package{Reference: "github.com/acme/app", VCS: pkg.VCSGit, VCSPath: "code", VCSRef: "v1.0.0"}
	file.Add(pkgEntry)
	file.Add(pkg.Package{Reference: pkgEntry.Reference, VCS: pkg.VCSGit, VCSPath: ".", VCSRef: "v0.1.0"})
	file.Add(pkg.Package{Reference: pkgEntry.Reference, VCS: pkg.VCSGit, VCSPath: "code", VCSRef: "v1.1.0"})

	if len(file.Packages) != 2 {
		t.Fatalf("packages = %d, want 2", len(file.Packages))
	}
	for _, entry := range file.Packages {
		if entry.Reference == pkgEntry.Reference && entry.VCSPath == "code" && entry.VCSRef != "v1.1.0" {
			t.Fatalf("entry = %+v, want the replaced release", entry)
		}
	}
}

func TestLoadMalformed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phpscript.sum")
	if err := os.WriteFile(path, []byte("packages: [unclosed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := pkg.Load(path); err == nil {
		t.Fatal("malformed yaml answered no error")
	}
}

// TestFile_LocalRoots covers the roots kept outside ext, in sum order.
func TestFile_LocalRoots(t *testing.T) {
	file := &pkg.File{Packages: []pkg.Package{
		{Reference: "app", VCS: pkg.VCSLocal},
		{Reference: "github.com/acme/lib", VCS: pkg.VCSGit, VCSRef: "v1.0.0"},
		{Reference: "vendor/acme/code", VCS: pkg.VCSLocal},
	}}
	roots := file.LocalRoots()
	if len(roots) != 2 || roots[0] != "app" || roots[1] != "vendor/acme/code" {
		t.Errorf("LocalRoots = %v, want [app vendor/acme/code]", roots)
	}
}

func TestFile_SaveError(t *testing.T) {
	file := &pkg.File{}
	if err := file.Save(filepath.Join(t.TempDir(), "missing", "phpscript.sum")); err == nil {
		t.Fatal("a missing parent answered no error")
	}
}

func TestFile_Save(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phpscript.sum")
	file := &pkg.File{Packages: []pkg.Package{
		{Reference: "github.com/acme/app", VCS: pkg.VCSGit, VCSPath: "code", VCSRef: "v1.0.0"},
		{Reference: "cdn.si/acme/app", VCS: pkg.VCSArchive, VCSPath: "https://cdn.si/acme/app.tgz", VCSRef: "abc"},
	}}
	if err := file.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := pkg.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Packages) != 2 || loaded.Packages[0] != file.Packages[0] || loaded.Packages[1] != file.Packages[1] {
		t.Fatalf("round trip = %+v", loaded.Packages)
	}
}
