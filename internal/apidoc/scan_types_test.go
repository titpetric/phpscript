package apidoc_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

func TestGenerateReadsASTSignatures(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "scantypes/probes.go", `package fake

import "context"

func registerTypeProbes(rt *Runtime) {
	rt.RegisterFunc("probe_bytes", probeBytes)
	rt.RegisterFunc("probe_slice", probeSlice)
	rt.RegisterFunc("probe_map", probeMap)
	rt.RegisterFunc("probe_iface", probeIface)
	rt.RegisterFunc("probe_pointer", probePointer)
	rt.RegisterFunc("probe_callback", probeCallback)
	rt.RegisterFunc("probe_variadic", probeVariadic)
	rt.RegisterFunc("probe_ref", probeRef)
	rt.RegisterFunc("probe_ctx", probeCtx)
	rt.RegisterFunc("probe_multi", probeMulti)
	rt.RegisterFunc("probe_unnamed", probeUnnamed)
	rt.RegisterFunc("probe_result", probeResult)
}

func setupTypeProbes(rt *Runtime) {
	rt.RegisterFunc("probe_plain", probePlain)
}

func probeBytes(data []byte) string { return string(data) }
func probeSlice(names []string) {}
func probeMap(values map[string]int) {}
func probeIface(value interface{}) {}
func probePointer(count *int) {}
func probeCallback(cmp func(int, int) int) {}
func probeVariadic(prefix string, rest ...string) {}
func probeRef(set func(interface{})) {}
func probeCtx(ctx context.Context, name string) {}
func probeMulti(first int, second string) (int, string) { return first, second }
func probeUnnamed(_ string) {}
func probeResult() *scanTypesResult { return &scanTypesResult{} }
func probePlain() {}

// scanTypesResult documents the result type.
type scanTypesResult struct{}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	for _, name := range []string{
		"probe_bytes", "probe_slice", "probe_map", "probe_iface", "probe_pointer",
		"probe_callback", "probe_variadic", "probe_ref", "probe_ctx", "probe_multi",
		"probe_unnamed", "probe_result", "probe_plain",
	} {
		rt.RegisterFunc(name, func() {})
	}

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"function probe_bytes(string $data): string",
		"function probe_slice(array $names): void",
		"function probe_map(array $values): void",
		"function probe_iface(mixed $value): void",
		"function probe_pointer(int $count): void",
		"function probe_callback(callable $cmp): void",
		"function probe_variadic(string $prefix, string ...$rest): void",
		"function probe_ref(&$set): void",
		"function probe_ctx(string $name): void",
		"function probe_multi(int $first, string $second): int|string",
		"function probe_unnamed(string $unused): void",
		"function probe_result(): mixed",
		"function probe_plain(): void",
		"// scanTypesResult documents the result type.",
		"#### other",
		"#### type probes",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated documentation lacks %q:\n%s", want, doc)
		}
	}
}
