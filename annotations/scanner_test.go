package annotations_test

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/annotations"
)

var testScannerFileSystem = fstest.MapFS{
	"app/deep/nested/handler.php": {Data: []byte(`<?php
// @route GET /nested
echo "nested";
`)},
	"vendor/acme/lib/routes.php": {Data: []byte(`<?php
// @route GET /vendored
echo "vendored";
`)},
	"public/annotated.php": {Data: []byte(`<?php
// @route GET /public
echo "public";
`)},
	"notes.txt":  {Data: []byte("// @route GET /notes")},
	"helper.php": {Data: []byte("<?php\nfunction helper() { return 1; }\n")},
}

func TestScannerReadsOnlyWhatAnApplicationPublishes(t *testing.T) {
	t.Parallel()
	registrar := &recordingRegistrar{}
	if err := annotations.NewRoute(testScannerFileSystem).Register(registrar); err != nil {
		t.Fatal(err)
	}

	got := slices.Clone(registrar.handled)
	slices.Sort(got)
	want := []string{"GET /nested", "GET /public"}
	if !slices.Equal(got, want) {
		t.Fatalf("registered %v, want %v", got, want)
	}
}

func TestScannerSkipsAnExcludedDirectory(t *testing.T) {
	t.Parallel()
	registrar := &recordingRegistrar{}
	route := annotations.NewRoute(testScannerFileSystem, annotations.WithExcludedDirectory("public"))
	if err := route.Register(registrar); err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(registrar.handled, []string{"GET /nested"}) {
		t.Fatalf("registered %v, want the nested route alone", registrar.handled)
	}
}

func TestScannerRefusesANilRoot(t *testing.T) {
	t.Parallel()
	err := annotations.NewRoute(nil).Register(&recordingRegistrar{})
	if err == nil {
		t.Fatal("a nil root filesystem was accepted")
	}
	if got := err.Error(); got != "annotations: nil root filesystem" {
		t.Errorf("error = %q, want it to name the missing filesystem", got)
	}
}
