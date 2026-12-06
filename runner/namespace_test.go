package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRegisterNamespace covers the registry and the install. The registry is
// process-wide and append-only. The namespace a test registers is a name that
// no binding package claims, with an installer that touches that name alone.
//
// RegisterNamespace drops a nil installer and an empty name. Either would
// reach a runtime mid-install, after a program had resolved part of its calls
// already.
func TestRegisterNamespace(t *testing.T) {
	rt.RegisterNamespace("Test\\Area", func(r *rt.Runtime) {
		r.RegisterFunc("test_area_probe", func() string { return "installed" })
	})
	if _, ok := rt.NamespaceInstaller("Test\\Area"); !ok {
		t.Fatal("the registered installer does not resolve")
	}
	// PHP resolves a name in any case. The import resolves it the same way.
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

// TestUseNamespace covers the change an import makes to a runtime. An import
// naming no contributed namespace leaves the surface alone. An import naming
// one runs the installer. A second import of the same namespace runs nothing
// further. The surface a runtime holds before the import is the guarantee the
// mechanism exists for.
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

// TestUseImports covers the program-level seam Run uses, needed by the
// bytecode engine. That engine compiles and runs a program whole and reaches
// no statement interpreter. The install happens before either engine starts.
// The loop passes over any statement importing no namespace.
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

// TestUseImportPaths covers three ways a file can name a contributed namespace:
// the namespace; a `use function` import of a symbol inside the namespace; a
// `use const` import. Those name one segment more. A path below a contributed
// namespace installs no deeper than one segment, whichever segment the install
// reads.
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

// TestUseImportReadsAKnownNamespaceOnce covers the import of a registered
// namespace seen twice, as `useImports` before the run and the `use` statement
// during it do: the second pass finds the namespace already installed and does
// not fall back to the namespace above. That parent would install too.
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
