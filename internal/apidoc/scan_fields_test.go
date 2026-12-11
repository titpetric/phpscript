package apidoc_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

type fieldScanPair struct {
	Left, Right int
	Label       string
	hidden      int
}

func newFieldScanPair() *fieldScanPair { return nil }

func TestScanDocsReadsFieldComments(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "internal/apidoc_test/pair.go", `package fake

func registerPair(rt *Runtime) {
	rt.RegisterConstructor("FieldScanPair", newFieldScanPair)
}

type fieldScanPair struct {
	// Left and Right hold the pair.
	Left, Right int

	// Label names the pair.
	Label string

	// hidden is unexported.
	hidden int
}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("FieldScanPair", newFieldScanPair)

	docs, err := pkg.ScanDocs(rt, dir)
	if err != nil {
		t.Fatal(err)
	}

	key := "github.com/titpetric/phpscript/internal/apidoc_test.fieldScanPair"
	entry := docs.Types[key]
	if entry == nil {
		t.Fatalf("the index documents no member of %s: %+v", key, docs.Types)
	}
	for _, name := range []string{"Left", "Right"} {
		if got, want := strings.Join(entry.Fields[name], " "), "Left and Right hold the pair."; got != want {
			t.Errorf("%s documents %q, want %q", name, got, want)
		}
	}
	if got, want := strings.Join(entry.Fields["Label"], " "), "Label names the pair."; got != want {
		t.Errorf("Label documents %q, want %q", got, want)
	}
	if _, ok := entry.Fields["hidden"]; ok {
		t.Error("an unexported field reached the index, and no script can read it")
	}
}
