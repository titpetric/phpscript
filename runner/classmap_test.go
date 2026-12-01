package runner

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"
)

// classMapTree holds a map entry for Acme\Thing and a file no entry names.
func classMapTree() fstest.MapFS {
	return fstest.MapFS{
		"ext/autoload.json": {Data: []byte(`{"roots":["app"],"classes":{"acme\\thing":"app/Thing.php"}}`)},
		"app/Thing.php": {Data: []byte(`<?php
namespace Acme;
class Thing { public function name() { return "map"; } }
`)},
		"app/Other.php": {Data: []byte(`<?php
namespace Acme;
class Other { public function name() { return "root"; } }
`)},
	}
}

// runClassMap runs src on a runtime over files and answers its output.
func runClassMap(t *testing.T, files fstest.MapFS, src string) string {
	t.Helper()
	var out strings.Builder
	rt, err := New(&out, Options{RootFS: files})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := rt.Load(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(prog); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestLoadClassMap covers a map read ahead of the runtime, a tree without one, and one that does not parse.
func TestLoadClassMap(t *testing.T) {
	if cm, err := LoadClassMap(classMapTree(), ClassMapName); err != nil || cm == nil {
		t.Fatalf("LoadClassMap = %v, %v, want a map", cm, err)
	}
	if cm, err := LoadClassMap(fstest.MapFS{}, ClassMapName); err != nil || cm != nil {
		t.Fatalf("missing map = %v, %v, want nil, nil", cm, err)
	}
	bad := fstest.MapFS{"ext/autoload.json": {Data: []byte("{")}}
	if _, err := LoadClassMap(bad, ClassMapName); err == nil {
		t.Fatal("a malformed map answered no error")
	}
}

// TestClassMap covers a map passed ahead of the runtimes a host builds.
func TestClassMap(t *testing.T) {
	cm, err := LoadClassMap(classMapTree(), ClassMapName)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	rt, err := New(&out, Options{RootFS: classMapTree(), ClassMap: cm})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := rt.Load(`<?php echo (new Acme\Thing)->name();`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(prog); err != nil {
		t.Fatal(err)
	}
	if out.String() != "map" {
		t.Errorf("output = %q, want map", out.String())
	}
}

// TestClassMapDoc covers the document the generator writes.
func TestClassMapDoc(t *testing.T) {
	var doc ClassMapDoc
	if err := json.Unmarshal([]byte(`{"roots":["app"],"classes":{"acme\\thing":"app/Thing.php"}}`), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Classes["acme\\thing"] != "app/Thing.php" || len(doc.Roots) != 1 {
		t.Errorf("doc = %+v", doc)
	}
}

// TestClassMapHit covers a class the generated map names.
func TestClassMapHit(t *testing.T) {
	got := runClassMap(t, classMapTree(), `<?php echo (new Acme\Thing)->name();`)
	if got != "map" {
		t.Errorf("output = %q, want map", got)
	}
}

// TestClassMapDiscovery covers a class below a map root that no entry names.
func TestClassMapDiscovery(t *testing.T) {
	got := runClassMap(t, classMapTree(), `<?php echo (new Acme\Other)->name();`)
	if got != "root" {
		t.Errorf("output = %q, want root", got)
	}
}

// TestClassMapFork covers a handler runtime resolving through the shared map.
func TestClassMapFork(t *testing.T) {
	var out strings.Builder
	rt, err := New(&out, Options{RootFS: classMapTree()})
	if err != nil {
		t.Fatal(err)
	}
	child := rt.Fork(&out)
	prog, err := child.Load(`<?php echo (new Acme\Thing)->name();`)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Run(prog); err != nil {
		t.Fatal(err)
	}
	if out.String() != "map" {
		t.Errorf("output = %q, want map", out.String())
	}
}

// TestClassMapMalformed covers a map that does not parse.
func TestClassMapMalformed(t *testing.T) {
	files := fstest.MapFS{"ext/autoload.json": {Data: []byte("{")}}
	if _, err := New(nil, Options{RootFS: files}); err == nil {
		t.Fatal("a malformed class map answered no error")
	}
}

// TestClassMapSkip covers a runtime built without the map, for a tool that loads the tree itself.
func TestClassMapSkip(t *testing.T) {
	files := fstest.MapFS{"ext/autoload.json": {Data: []byte("{")}}
	if _, err := New(nil, Options{RootFS: files, SkipClassMap: true}); err != nil {
		t.Fatalf("SkipClassMap answered %v", err)
	}
}
