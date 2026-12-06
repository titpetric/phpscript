package pexec_test

import (
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps/pexec"
)

// escapeRuntime returns a runtime with the process bindings installed.
func escapeRuntime(t *testing.T) *runner.Runtime {
	t.Helper()

	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	pkg.RegisterRoot(rt, "")
	return rt
}

// invoke calls name on rt and returns the string it answered.
func invoke(t *testing.T, rt *runner.Runtime, name string, args ...any) string {
	t.Helper()

	value, err := rt.InvokeNamed(name, args...)
	if err != nil {
		t.Fatalf("%s(%v): %v", name, args, err)
	}
	text, ok := value.(string)
	if !ok {
		t.Fatalf("%s(%v) returned %T, want a string", name, args, value)
	}
	return text
}

// TestEscapeshellcmd pins the quote pairing against php. A quote with a partner
// later in the string is the author's own quoting and stays; a stray one, and
// one of the other kind found while a quote is open, gets a backslash. Every
// expectation here came from running the same string through php.
func TestEscapeshellcmd(t *testing.T) {
	t.Parallel()
	rt := escapeRuntime(t)
	for _, test := range []struct {
		in   string
		want string
	}{
		{in: "a; rm -rf /", want: `a\; rm -rf /`},
		{in: "echo 'a b'", want: "echo 'a b'"},
		{in: "it's", want: `it\'s`},
		{in: `a"b"c`, want: `a"b"c`},
		{in: "x*?[]", want: `x\*\?\[\]`},
		{in: "'a'b'", want: `'a'b\'`},
		{in: `a'b"c'd`, want: `a'b\"c'd`},
		{in: `"x", 'y'`, want: `"x", 'y'`},
		{in: "no meta", want: "no meta"},
		{in: "a|b&c", want: `a\|b\&c`},
		{in: `back\slash`, want: `back\\slash`},
		{in: "", want: ""},
	} {
		if got := invoke(t, rt, "escapeshellcmd", test.in); got != test.want {
			t.Errorf("escapeshellcmd(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

// TestEscapeshellarg pins the quoting that is actually safe for an argument:
// everything is inside single quotes, where only the quote itself is special,
// and escapeshellarg splices that quote out and back in escaped.
func TestEscapeshellarg(t *testing.T) {
	t.Parallel()
	rt := escapeRuntime(t)
	for _, test := range []struct {
		in   string
		want string
	}{
		{in: "a b", want: `'a b'`},
		{in: "it's", want: `'it'\''s'`},
		{in: "", want: `''`},
		{in: "; rm -rf /", want: `'; rm -rf /'`},
	} {
		if got := invoke(t, rt, "escapeshellarg", test.in); got != test.want {
			t.Errorf("escapeshellarg(%q) = %q, want %q", test.in, got, test.want)
		}
	}
}

// lastLine runs command through system() in a script and answers the printed
// page. The script prefixes the return value so the command's own output does
// not read as the return value.
func lastLine(t *testing.T, command string) string {
	t.Helper()

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	pkg.RegisterRoot(rt, "")
	program, err := rt.Load(`<?php echo "|" . system(` + strconv.Quote(command) + `);`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

// TestLastLine covers what system() answers with. The output has already
// reached the page. system keeps only the last line, and a stream that ends
// without a newline still has one.
func TestLastLine(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		command string
		want    string
	}{
		{name: "trailing newline", command: `printf 'a\nb\n'`, want: "b"},
		{name: "no trailing newline", command: `printf 'a\nb'`, want: "b"},
		{name: "split across writes", command: `printf 'a\nlast'; printf ' part\n'`, want: "last part"},
		{name: "one line", command: `printf 'only\n'`, want: "only"},
		{name: "nothing", command: `true`, want: ""},
		{name: "trailing blanks trimmed", command: `printf 'a\nb  \t\n'`, want: "b"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := lastLine(t, test.command); !strings.HasSuffix(got, "|"+test.want) {
				t.Errorf("system(%q) printed %q, want the last line %q", test.command, got, test.want)
			}
		})
	}
}
