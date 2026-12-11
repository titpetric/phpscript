package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestRegisterNamespace(t *testing.T) {
	rt.RegisterNamespace("Test\\Area", func(r *rt.Runtime) {
		r.RegisterFunc("test_area_probe", func() string { return "installed" })
	})
	if _, ok := rt.NamespaceInstaller("Test\\Area"); !ok {
		t.Fatal("the registered installer does not resolve")
	}
	if _, ok := rt.NamespaceInstaller("\\test\\area"); !ok {
		t.Error("the installer does not resolve case-insensitively, or through a leading separator")
	}
	if _, ok := rt.NamespaceInstaller("Test\\Missing"); ok {
		t.Error("an unregistered namespace resolves to an installer")
	}

	rt.RegisterNamespace("Test\\Dropped", nil)
	if _, ok := rt.NamespaceInstaller("Test\\Dropped"); ok {
		t.Error("a nil installer was registered")
	}
	rt.RegisterNamespace("", func(*rt.Runtime) {})
	if _, ok := rt.NamespaceInstaller(""); ok {
		t.Error("an unnamed namespace was registered")
	}
}

func TestUseNamespace(t *testing.T) {
	installs := 0
	rt.RegisterNamespace("Test\\Counted", func(r *rt.Runtime) {
		installs++
		r.RegisterFunc("test_counted_probe", func() string { return "installed" })
	})

	r := mustNew(t, &strings.Builder{}, rt.Options{})
	if r.FunctionExists("test_counted_probe") {
		t.Fatal("a bare runtime answers for the binding before anything imported it")
	}
	if r.UseNamespace("Test\\Nothing") {
		t.Error("an unregistered namespace reported an install")
	}
	if !r.UseNamespace("Test\\Counted") {
		t.Fatal("the import reported no install")
	}
	if !r.FunctionExists("test_counted_probe") {
		t.Error("the binding does not resolve after the import")
	}
	if r.UseNamespace("test\\counted") {
		t.Error("a second import of the same namespace reported an install")
	}
	if installs != 1 {
		t.Errorf("the installer ran %d times, want 1", installs)
	}
}

func TestUseImports(t *testing.T) {
	rt.RegisterNamespace("Test\\Program", func(r *rt.Runtime) {
		r.RegisterFunc("test_program_probe", func() string { return "installed" })
	})

	out, err := runGlobals(t, nil, `<?php use Test\Program; echo test_program_probe();`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if want := "installed"; out != want {
		t.Errorf("the binding does not resolve after the program's imports ran: %q", out)
	}
}

func TestUseImportPaths(t *testing.T) {
	rt.RegisterNamespace("Test\\Symbol", func(r *rt.Runtime) {
		r.RegisterFunc("test_symbol_probe", func() string { return "installed" })
	})

	for _, src := range []string{
		`<?php use Test\Symbol; echo test_symbol_probe();`,
		`<?php use function Test\Symbol\thing; echo test_symbol_probe();`,
		`<?php use \Test\Symbol; echo test_symbol_probe();`,
	} {
		out, err := runGlobals(t, nil, src)
		if err != nil {
			t.Fatalf("run %q: %v", src, err)
		}
		if want := "installed"; out != want {
			t.Errorf("%s installed nothing: %q", src, out)
		}
	}

	out, err := runGlobals(t, nil, `<?php use function Test\Symbol\thing\deeper; echo test_symbol_probe();`)
	if err == nil {
		t.Errorf("an import two segments below the namespace installed it: %q", out)
	}
}

func TestUseImportReadsAKnownNamespaceOnce(t *testing.T) {
	parentInstalls := 0
	rt.RegisterNamespace("Test\\Twice", func(*rt.Runtime) { parentInstalls++ })
	rt.RegisterNamespace("Test\\Twice\\Child", func(*rt.Runtime) {})

	if _, err := runGlobals(t, nil, `<?php use Test\Twice\Child; use Test\Twice\Child;`); err != nil {
		t.Fatalf("run: %v", err)
	}
	if parentInstalls != 0 {
		t.Fatalf("the parent installed %d times from an import of its child", parentInstalls)
	}

	if _, err := runGlobals(t, nil, `<?php use function Test\Twice\Child\fn;`); err != nil {
		t.Fatalf("run: %v", err)
	}
	if parentInstalls != 0 {
		t.Fatalf("a symbol of an installed namespace installed the parent")
	}

	if _, err := runGlobals(t, nil, `<?php use function Test\Twice\unknown;`); err != nil {
		t.Fatalf("run: %v", err)
	}
	if parentInstalls != 1 {
		t.Fatalf("a symbol of a namespace falls back to it once: %d installs", parentInstalls)
	}
}
