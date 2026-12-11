package ps_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	pexec "github.com/titpetric/phpscript/stdlib/ps"
)

var bindings = []string{
	"exec", "system", "passthru", "shell_exec",
	"escapeshellarg", "escapeshellcmd",
	"posix_getpid", "getmypid",
}

func runPExec(t *testing.T, dir, src string) string {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	pexec.RegisterPExecRoot(rt, dir)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

func TestRegisterPExec(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, &strings.Builder{}, runner.Options{})
	if rt.FunctionExists("shell_exec") {
		t.Fatal("a bare runtime answers for shell_exec before anything registered it")
	}

	pexec.RegisterPExec(rt)
	for _, name := range bindings {
		if !rt.FunctionExists(name) {
			t.Errorf("%s does not resolve after Register", name)
		}
	}

	working, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(runPExec(t, "", `<?php echo shell_exec("pwd");`)); got != working {
		t.Errorf("a command started in %q, want the process directory %q", got, working)
	}
}

func TestRegisterPExecRoot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}

	if got := strings.TrimSpace(runPExec(t, dir, `<?php echo shell_exec("pwd");`)); got != resolved {
		t.Errorf("a command started in %q, want the bound root %q", got, resolved)
	}

	program, err := parser.Parse(`<?php echo shell_exec("pwd");`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	pexec.RegisterPExec(rt)
	pexec.RegisterPExecRoot(rt, dir)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != resolved {
		t.Errorf("after a second RegisterRoot a command started in %q, want %q", got, resolved)
	}
}

func TestRegisterNamesTheRunningProcess(t *testing.T) {
	t.Parallel()
	want := strconv.Itoa(os.Getpid())
	if got := runPExec(t, "", `<?php echo posix_getpid();`); got != want {
		t.Errorf("posix_getpid() = %q, want %q", got, want)
	}
	if got := runPExec(t, "", `<?php echo getmypid();`); got != want {
		t.Errorf("getmypid() = %q, want %q", got, want)
	}
}
