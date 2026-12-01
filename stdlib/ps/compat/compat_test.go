package compat_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	"github.com/titpetric/phpscript/stdlib/ps/compat"
)

// TestRegister covers all three families one call installs: the ob_* buffers,
// the clock and date shims, the preg_* functions. A host building a Runtime
// without stdlib calls this one function for all three. A family this call
// omits is a family no script can reach.
func TestRegister(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, &strings.Builder{}, runner.Options{})
	if rt.FunctionExists("ob_start") {
		t.Fatal("a bare runtime answers for ob_start before anything registered it")
	}

	compat.Register(rt)
	for _, name := range []string{
		"ob_start", "ob_get_level", "ob_get_contents", "ob_get_clean",
		"ob_end_clean", "ob_end_flush", "ob_get_flush",
		"time", "microtime", "strtotime", "date",
		"preg_match", "preg_match_all", "preg_replace",
		"preg_replace_callback", "preg_split", "preg_quote",
	} {
		if !rt.FunctionExists(name) {
			t.Errorf("%s does not resolve after Register", name)
		}
	}
}

// runScript runs src on a runtime with the stdlib installed and returns
// what reached the real output. It drives the bindings through the VM, because
// buffering must hold up there. Buffering works by intercepting what echo and
// inline HTML write, not by anything a script can observe directly.
func runScript(t *testing.T, src string) string {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

// TestOutputBufferingIsWiredByImport covers the blank import: stdlib installs
// the ob_* family without naming this package; a script can call it.
func TestOutputBufferingIsWiredByImport(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		php  string
		want string
	}{
		{
			name: "captured output does not reach the writer",
			php:  `<?php echo "before;"; ob_start(); echo "captured;"; ob_end_clean(); echo "after";`,
			want: "before;after",
		},
		{
			name: "ob_get_clean hands the text back",
			php:  `<?php ob_start(); echo "captured"; echo "[" . ob_get_clean() . "]";`,
			want: "[captured]",
		},
		{
			name: "ob_get_contents leaves the buffer open",
			php:  `<?php ob_start(); echo "text"; $seen = ob_get_contents(); $rest = ob_get_clean(); echo $seen . "/" . $rest;`,
			want: "text/text",
		},
		{
			name: "buffers nest",
			php:  `<?php ob_start(); echo "outer("; ob_start(); echo "inner"; echo ob_get_clean() . ")"; echo ob_get_clean();`,
			want: "outer(inner)",
		},
		{
			name: "ob_end_flush writes to the enclosing level",
			php:  `<?php ob_start(); echo "kept;"; ob_end_flush(); echo "then";`,
			want: "kept;then",
		},
		{
			name: "ob_get_flush both returns and writes",
			php:  `<?php ob_start(); echo "text;"; $seen = ob_get_flush(); echo "seen=" . $seen;`,
			want: "text;seen=text;",
		},
		{
			name: "levels are counted",
			php:  `<?php echo ob_get_level(); ob_start(); ob_start(); $n = ob_get_level(); ob_end_clean(); ob_end_clean(); echo $n . ob_get_level();`,
			want: "020",
		},
		{
			name: "inline HTML is captured too",
			php:  `<?php ob_start(); ?>markup<?php echo "[" . ob_get_clean() . "]";`,
			want: "[markup]",
		},
		{
			// PHP distinguishes "no buffer" from "an empty buffer". A script
			// tells them apart with ===.
			name: "no active buffer reports false",
			php:  `<?php echo ob_get_contents() === false ? "false" : "string"; ob_start(); echo ob_get_clean() === "" ? ";empty" : ";other";`,
			want: "false;empty",
		},
		{
			name: "ending a buffer that is not there reports false",
			php:  `<?php echo ob_end_clean() ? "ended" : "none"; echo ob_get_clean() === false ? ";false" : ";string";`,
			want: "none;false",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runScript(t, test.php); got != test.want {
				t.Fatalf("output = %q, want %q", got, test.want)
			}
		})
	}
}

// TestBuffersAreScopedToOneRuntime pins what lets concurrent requests buffer at
// the same time: the stack belongs to the runtime holding the bindings
// on, not to the package.
func TestBuffersAreScopedToOneRuntime(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php ob_start(); echo "captured"; $text = ob_get_clean(); echo "[" . $text . "]" . ob_get_level();`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var first, second strings.Builder
	firstRT := testutil.Runtime(t, &first, runner.Options{})
	secondRT := testutil.Runtime(t, &second, runner.Options{})
	stdlib.Register(firstRT)
	stdlib.Register(secondRT)

	// The test leaves the first runtime mid-capture. A shared stack would leak
	// into the second one's level count and swallow its output.
	firstRT.PushOutput(&strings.Builder{})

	if err := secondRT.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := second.String(); got != "[captured]0" {
		t.Fatalf("output = %q, want %q", got, "[captured]0")
	}
	if got := first.String(); got != "" {
		t.Fatalf("first runtime wrote %q, want nothing", got)
	}
}
