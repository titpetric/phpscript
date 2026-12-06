package apidoc_test

import (
	"io"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestGenerateAreas covers the entry point with an owners map: the page groups by
// namespace where Generate groups by Go package.
func TestGenerateAreas(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	rt.RegisterFunc("probe_area_fn", func() int { return 1 })
	page, err := pkg.GenerateAreas(rt, "../..", pkg.Owners{Funcs: map[string]string{"probe_area_fn": `Runtime\PS\Test\Probe`}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page, "### Runtime\\PS\\Test\\Probe\n") || !strings.Contains(page, "function probe_area_fn(): int") {
		t.Errorf("page lacks the area heading or the function")
	}
	plain, err := pkg.Generate(rt, "../..")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain, "Runtime\\PS\\Test\\Probe") {
		t.Error("Generate named an area")
	}
}
