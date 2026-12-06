package runner_test

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	rt "github.com/titpetric/phpscript/runner"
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
	r, err := rt.New(&out, rt.Options{RootFS: files})
	if err != nil {
		t.Fatal(err)
	}
	prog, err := r.Load(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(prog); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// TestClassMap covers a map read ahead of the runtime, the document the
// generator writes, a hit, discovery below a root, a fork sharing the map, and
// the refusal and the skip a malformed map gets.
func TestClassMap(t *testing.T) {
	t.Run("load", func(t *testing.T) {
		if cm, err := rt.LoadClassMap(classMapTree(), rt.ClassMapName); err != nil || cm == nil {
			t.Fatalf("LoadClassMap = %v, %v, want a map", cm, err)
		}
		if cm, err := rt.LoadClassMap(fstest.MapFS{}, rt.ClassMapName); err != nil || cm != nil {
			t.Fatalf("missing map = %v, %v, want nil, nil", cm, err)
		}
		bad := fstest.MapFS{"ext/autoload.json": {Data: []byte("{")}}
		if _, err := rt.LoadClassMap(bad, rt.ClassMapName); err == nil {
			t.Fatal("a malformed map answered no error")
		}
	})

	t.Run("doc", func(t *testing.T) {
		var doc rt.ClassMapDoc
		if err := json.Unmarshal([]byte(`{"roots":["app"],"classes":{"acme\\thing":"app/Thing.php"}}`), &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Classes["acme\\thing"] != "app/Thing.php" || len(doc.Roots) != 1 {
			t.Errorf("doc = %+v", doc)
		}
	})

	t.Run("map passed ahead", func(t *testing.T) {
		cm, err := rt.LoadClassMap(classMapTree(), rt.ClassMapName)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		r, err := rt.New(&out, rt.Options{RootFS: classMapTree(), ClassMap: cm})
		if err != nil {
			t.Fatal(err)
		}
		prog, err := r.Load(`<?php echo (new Acme\Thing)->name();`)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Run(prog); err != nil {
			t.Fatal(err)
		}
		if out.String() != "map" {
			t.Errorf("output = %q, want map", out.String())
		}
	})

	t.Run("hit", func(t *testing.T) {
		got := runClassMap(t, classMapTree(), `<?php echo (new Acme\Thing)->name();`)
		if got != "map" {
			t.Errorf("output = %q, want map", got)
		}
	})

	t.Run("discovery", func(t *testing.T) {
		got := runClassMap(t, classMapTree(), `<?php echo (new Acme\Other)->name();`)
		if got != "root" {
			t.Errorf("output = %q, want root", got)
		}
	})

	t.Run("fork", func(t *testing.T) {
		var out strings.Builder
		r, err := rt.New(&out, rt.Options{RootFS: classMapTree()})
		if err != nil {
			t.Fatal(err)
		}
		child := r.Fork(&out)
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
	})

	t.Run("malformed", func(t *testing.T) {
		files := fstest.MapFS{"ext/autoload.json": {Data: []byte("{")}}
		if _, err := rt.New(nil, rt.Options{RootFS: files}); err == nil {
			t.Fatal("a malformed class map answered no error")
		}
	})

	t.Run("skip", func(t *testing.T) {
		files := fstest.MapFS{"ext/autoload.json": {Data: []byte("{")}}
		if _, err := rt.New(nil, rt.Options{RootFS: files, SkipClassMap: true}); err != nil {
			t.Fatalf("SkipClassMap answered %v", err)
		}
	})
}
