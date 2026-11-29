package bindings_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestRegisterFmt covers the import, the dotted name, the verbs.
func TestRegisterFmt(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Fmt`, []gotest.Case{
		{Src: `use Runtime\Go; import "fmt"; echo fmt.Sprintf("%s=%d", "n", 42);`, Want: "n=42"},
		{Src: `use Runtime\Go; import "fmt"; echo fmt.Sprintf("%.2f|%t|%q", 1.5, true, "a");`, Want: `1.50|true|"a"`},
		{Src: `use Runtime\Go; import "fmt"; echo fmt.Sprint("a", 1, 2, "b");`, Want: "a1 2b"},
		{Src: `use Runtime\Go; import "fmt"; echo fmt.Sprintln("a", "b");`, Want: "a b\n"},
		{Src: `use Runtime\Go; import "fmt"; try { throw fmt.Errorf("failed: %d", 42); } catch (error $e) { echo $e; }`, Want: "failed: 42"},
		// The area answers under its own name as well, as every area does.
		{Src: `use Runtime\Go\Fmt; echo Fmt\Sprintf("%d", 7);`, Want: "7"},
		// The default runtime installs none of it.
		{Src: `echo function_exists('Runtime\Go\Fmt\Sprintf') ? "carried" : "absent";`, Want: "absent"},
	})
}

// TestFmtNamespace pins the registration an import resolves to.
func TestFmtNamespace(t *testing.T) {
	if _, ok := runner.NamespaceInstaller(`Runtime\Go\Fmt`); !ok {
		t.Error("the area is not registered")
	}
	install, ok := runner.NamespaceInstaller(`Runtime\Go\Fmt`)
	if !ok {
		t.Fatal("the area is not registered")
	}
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	install(rt)
	if !rt.FunctionExists(`Runtime\Go\Fmt\Sprintf`) {
		t.Error("Sprintf is undefined")
	}
}
