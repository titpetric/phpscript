package sumfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissing(t *testing.T) {
	file, err := Load(filepath.Join(t.TempDir(), "phpscript.sum"))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Packages) != 0 {
		t.Fatalf("packages = %v, want none", file.Packages)
	}
}

func TestFile_AddAndGet(t *testing.T) {
	file := &File{}
	pkg := Package{Reference: "github.com/acme/app", VCS: VCSGit, VCSPath: "code", VCSRef: "v1.0.0"}
	file.Add(pkg)
	file.Add(Package{Reference: pkg.Reference, VCS: VCSGit, VCSPath: ".", VCSRef: "v0.1.0"})
	file.Add(Package{Reference: pkg.Reference, VCS: VCSGit, VCSPath: "code", VCSRef: "v1.1.0"})

	if len(file.Packages) != 2 {
		t.Fatalf("packages = %d, want 2", len(file.Packages))
	}
	for _, entry := range file.Packages {
		if entry.Reference == pkg.Reference && entry.VCSPath == "code" && entry.VCSRef != "v1.1.0" {
			t.Fatalf("entry = %+v, want the replaced release", entry)
		}
	}
}

func TestLoadMalformed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phpscript.sum")
	if err := os.WriteFile(path, []byte("packages: [unclosed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("malformed yaml answered no error")
	}
}

// TestFile_LocalRoots covers the roots kept outside ext, in sum order.
func TestFile_LocalRoots(t *testing.T) {
	file := &File{Packages: []Package{
		{Reference: "app", VCS: VCSLocal},
		{Reference: "github.com/acme/lib", VCS: VCSGit, VCSRef: "v1.0.0"},
		{Reference: "vendor/acme/code", VCS: VCSLocal},
	}}
	roots := file.LocalRoots()
	if len(roots) != 2 || roots[0] != "app" || roots[1] != "vendor/acme/code" {
		t.Errorf("LocalRoots = %v, want [app vendor/acme/code]", roots)
	}
}

func TestFile_SaveError(t *testing.T) {
	file := &File{}
	if err := file.Save(filepath.Join(t.TempDir(), "missing", "phpscript.sum")); err == nil {
		t.Fatal("a missing parent answered no error")
	}
}

func TestFile_Save(t *testing.T) {
	path := filepath.Join(t.TempDir(), "phpscript.sum")
	file := &File{Packages: []Package{
		{Reference: "github.com/acme/app", VCS: VCSGit, VCSPath: "code", VCSRef: "v1.0.0"},
		{Reference: "cdn.si/acme/app", VCS: VCSArchive, VCSPath: "https://cdn.si/acme/app.tgz", VCSRef: "abc"},
	}}
	if err := file.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Packages) != 2 || loaded.Packages[0] != file.Packages[0] || loaded.Packages[1] != file.Packages[1] {
		t.Fatalf("round trip = %+v", loaded.Packages)
	}
}
