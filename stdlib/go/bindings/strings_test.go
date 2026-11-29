package bindings_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/gotest"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// TestRegisterStrings covers the import and its alias.
func TestRegisterStrings(t *testing.T) {
	gotest.Run(t, `Runtime\Go\Strings`, []gotest.Case{
		{Src: `use Runtime\Go\Strings; echo implode("|", Strings\Fields("  a b   c "));`, Want: "a|b|c"},
		{Src: `use Runtime\Go\Strings; echo implode("|", Strings\Split("a,b,c", ","));`, Want: "a|b|c"},
		{Src: `use Runtime\Go\Strings; var_dump(Strings\Contains("seafood", "foo"), Strings\HasPrefix("go", "g"), Strings\HasSuffix("go", "x"));`, Want: "bool(true)\nbool(true)\nbool(false)\n"},
		{Src: `use Runtime\Go\Strings; echo Strings\Index("chicken", "ken"), Strings\LastIndex("go gopher", "go"), Strings\Count("cheese", "e");`, Want: "433"},
		{Src: `use Runtime\Go\Strings; echo Strings\Repeat("ab", 3), Strings\ToUpper("abc"), Strings\TrimSpace("  x "), Strings\TrimPrefix("prefix-a", "prefix-");`, Want: "abababABCxa"},
		{Src: `echo function_exists('Runtime\Go\Strings\Fields') ? "carried" : "absent";`, Want: "absent"},
	})
}

// TestRegisterStringsInstallsOnImportOnly pins the installer's names.
func TestRegisterStringsInstallsOnImportOnly(t *testing.T) {
	install, ok := runner.NamespaceInstaller(`Runtime\Go\Strings`)
	if !ok {
		t.Fatal("the area is not registered")
	}
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	install(rt)
	if !rt.FunctionExists(`Runtime\Go\Strings\Fields`) {
		t.Error("Register left Fields undefined")
	}
	if _, ok := runner.NamespaceInstaller(`Runtime\Go\Strings`); !ok {
		t.Error("the namespace is not registered")
	}
}
