package sumfile

import (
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
	got, ok := file.Get(pkg)
	if !ok || got.VCSRef != "v1.1.0" {
		t.Fatalf("get = %+v, %v", got, ok)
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
