package apidoc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

type scanProbeType struct{}

func (scanProbeType) Value(count int) string { return "" }

func (*scanProbeType) Pointer(flag bool) {}

func newScanProbeType() *scanProbeType { return nil }

func writeGoFixture(t *testing.T, root, rel, src string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateResolvesSamePackageIdent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "probe/probe.go", `package fake

func registerProbeIdent(rt *Runtime) {
	rt.RegisterFunc("probe_ident", scanProbeIdent)
}

// scanProbeIdent is the registered function.
func scanProbeIdent(name string) int { return 0 }
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterFunc("probe_ident", func(string) int { return 0 })

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"// probe_ident is the registered function.",
		"function probe_ident(string $name): int",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated documentation lacks %q:\n%s", want, doc)
		}
	}
}

func TestGenerateResolvesSelectorWithMatchingQualifier(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "regexp/regexp.go", `package fake

func Compile(pattern string) (int, error) { return 0, nil }
`)
	writeGoFixture(t, dir, "probe/probe.go", `package fake

import "regexp"

func registerSelector(rt *Runtime) {
	rt.RegisterFunc("probe_selector", regexp.Compile)
}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterFunc("probe_selector", func() bool { return false })

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := "function probe_selector(string $pattern): int"; !strings.Contains(doc, want) {
		t.Errorf("generated documentation lacks %q:\n%s", want, doc)
	}
}

func TestGenerateIgnoresSelectorQualifierMismatch(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "engine/engine.go", `package fake

func Compile(first, second int) {}
`)
	writeGoFixture(t, dir, "probe/probe.go", `package fake

import "regexp"

func registerSelector(rt *Runtime) {
	rt.RegisterFunc("probe_selector", regexp.Compile)
}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterFunc("probe_selector", func() bool { return true })

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := "function probe_selector(): bool"; !strings.Contains(doc, want) {
		t.Errorf("generated documentation lacks %q:\n%s", want, doc)
	}
	if strings.Contains(doc, "int $first") {
		t.Errorf("the scan read a namesake from another package:\n%s", doc)
	}
}

func TestGenerateReadsMethodDeclarations(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "internal/apidoc_test/probe.go", `package fake

func registerProbeType(rt *Runtime) {
	rt.RegisterConstructor("ProbeType", newScanProbeType)
}

func newScanProbeType() *scanProbeType { return nil }

// Value reads a count.
func (scanProbeType) Value(count int) string { return "" }

// Pointer takes a flag.
func (*scanProbeType) Pointer(flag bool) {}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("ProbeType", newScanProbeType)

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"// value reads a count.",
		"public function value(int $count): string",
		"// pointer takes a flag.",
		"public function pointer(bool $flag): void",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated documentation lacks %q:\n%s", want, doc)
		}
	}
}

func TestGenerateSkipsTestAndVendorSources(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "testdata/hidden.go", `package fake

func registerHidden(rt *Runtime) {
	rt.RegisterFunc("probe_hidden", hiddenFunc)
}

func hiddenFunc(name string) {}
`)
	writeGoFixture(t, dir, "probe/hidden_test.go", `package fake

func registerHiddenTest(rt *Runtime) {
	rt.RegisterFunc("probe_hidden_test", hiddenTestFunc)
}

func hiddenTestFunc(name string) {}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterFunc("probe_hidden", func() {})
	rt.RegisterFunc("probe_hidden_test", func() {})

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"function probe_hidden(): void",
		"function probe_hidden_test(): void",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated documentation lacks %q:\n%s", want, doc)
		}
	}
	if strings.Contains(doc, "string $name") {
		t.Errorf("a skipped source reached the scan:\n%s", doc)
	}
}
