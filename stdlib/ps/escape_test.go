package ps_test

import (
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func escapeRuntime(t *testing.T) *runner.Runtime {
	t.Helper()

	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	pkg.RegisterPExecRoot(rt, "")
	return rt
}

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

func lastLine(t *testing.T, command string) string {
	t.Helper()

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	pkg.RegisterPExecRoot(rt, "")
	program, err := rt.Load(`<?php echo "|" . system(` + strconv.Quote(command) + `);`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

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
