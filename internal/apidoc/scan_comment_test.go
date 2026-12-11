package apidoc_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

func TestGenerateReadsRegistrationComments(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeGoFixture(t, dir, "probe/probe.go", `package fake

func registerComments(rt *Runtime) {
	// probe_stmt is the registration comment.
	rt.RegisterFunc("probe_stmt", stmtProbe)

	// probe_pref is the registration comment.
	rt.RegisterFunc("probe_pref", prefProbe)

	rt.RegisterFunc("probe_decl", declProbe)

	rt.RegisterFunc("probe_block", blockProbe)

	rt.RegisterFunc("probe_direct", directProbe)
}

//go:noinline
// directProbe keeps its comment.
func directProbe() {}

/*
blockProbe carries a block comment.
It has two lines.
*/
func blockProbe() {}

// declProbe returns from the declaration.
func declProbe(a string) int { return 0 }

// prefProbe is the declaration comment.
func prefProbe() {}

func stmtProbe() {}
`)

	rt := testutil.Runtime(t, nil, runner.Options{})
	for _, name := range []string{"probe_stmt", "probe_pref", "probe_decl", "probe_block", "probe_direct"} {
		rt.RegisterFunc(name, func() {})
	}

	doc, err := pkg.Generate(rt, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"// probe_stmt is the registration comment.",
		"// probe_pref is the registration comment.",
		"// probe_decl returns from the declaration.",
		" * probe_block carries a block comment.",
		" * It has two lines.",
		"// probe_direct keeps its comment.",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("generated documentation lacks %q:\n%s", want, doc)
		}
	}
	for _, bad := range []string{"go:noinline", "declProbe returns", "blockProbe carries", "declaration comment"} {
		if strings.Contains(doc, bad) {
			t.Errorf("generated documentation carries %q:\n%s", bad, doc)
		}
	}
}
