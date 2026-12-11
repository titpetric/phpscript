package stdlib_test

import (
	"io"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

var pexecNames = []string{
	"exec", "system", "passthru", "shell_exec",
	"escapeshellarg", "escapeshellcmd",
	"posix_getpid", "getmypid",
}

func mountScript(t *testing.T, profile stdlib.Profile, flat bool, src string) (string, error) {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	if flat {
		rt = testutil.FlatRuntime(t, &out, runner.Options{})
	}
	stdlib.Mount(rt, profile)
	err = rt.Run(prog)
	return out.String(), err
}

func listPexec() string {
	return `<?php
foreach (array("` + strings.Join(pexecNames, `", "`) + `") as $name) {
	if (function_exists($name)) { echo $name, " "; }
}
echo "none";`
}

func TestMountGoBindsHeader(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{Runtime: "go"})
	stdlib.Mount(rt, stdlib.Secure)
	for _, name := range []string{"header", "http_response_code", "getallheaders"} {
		if _, ok := rt.LookupFunc(name); !ok {
			t.Errorf("the go runtime installed no %s", name)
		}
	}
}

func TestMountSecureExcludesExec(t *testing.T) {
	t.Parallel()
	calls := []struct {
		name string
		php  string
		want string
	}{
		{"function_exists", listPexec(), "none"},
		{"direct call", `<?php echo strlen("abc"); exec("echo hi");`, "undefined function exec"},
		{"call_user_func", `<?php echo strlen("abc"); call_user_func("shell_exec", "echo hi");`, "must be a valid callback"},
		{"variable function", `<?php echo strlen("abc"); $fn = "system"; $fn("echo hi");`, "not callable"},
	}
	for _, engine := range []struct {
		name string
		flat bool
	}{{"interpreter", false}, {"flatstack", true}} {
		t.Run(engine.name, func(t *testing.T) {
			for _, tc := range calls {
				t.Run(tc.name, func(t *testing.T) {
					out, err := mountScript(t, stdlib.Secure, engine.flat, tc.php)
					if tc.name == "function_exists" {
						if err != nil {
							t.Fatalf("run: %v", err)
						}
						if out != tc.want {
							t.Fatalf("defined under Secure: got %q, want %q", out, tc.want)
						}
						return
					}
					if out != "3" {
						t.Fatalf("secure surface broken: strlen printed %q", out)
					}
					if err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("want error containing %q, got %v", tc.want, err)
					}
				})
			}
		})
	}
}

func TestMountExecEnablesExec(t *testing.T) {
	t.Parallel()
	out, err := mountScript(t, stdlib.Secure|stdlib.Exec, false, listPexec())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if want := strings.Join(pexecNames, " ") + " none"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
	out, err = mountScript(t, stdlib.Secure|stdlib.Exec, false, `<?php echo trim(shell_exec("echo mounted"));`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != "mounted" {
		t.Fatalf("shell_exec under Secure|Exec printed %q", out)
	}
}

func TestRegisterKeepsFullSurface(t *testing.T) {
	t.Parallel()
	if got, want := runScript(t, listPexec()), strings.Join(pexecNames, " ")+" none"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRegisterFSKeepsTheProfile(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		profile stdlib.Profile
		want    string
	}{
		{"secure", stdlib.Secure, "none"},
		{"secure|exec", stdlib.Secure | stdlib.Exec, strings.Join(pexecNames, " ") + " none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prog, err := parser.Parse(listPexec())
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			var out strings.Builder
			rt := testutil.Runtime(t, &out, runner.Options{})
			stdlib.Mount(rt, tc.profile)
			stdlib.RegisterFS(rt, ".")
			if err := rt.Run(prog); err != nil {
				t.Fatalf("run: %v", err)
			}
			if out.String() != tc.want {
				t.Fatalf("after RegisterFS: got %q, want %q", out.String(), tc.want)
			}
		})
	}
}

func TestMountSelectedAreas(t *testing.T) {
	narrow := testutil.Runtime(t, io.Discard, runner.Options{Areas: []string{`Runtime\PS\Core\Strings`}})
	stdlib.Register(narrow)
	if !narrow.FunctionExists("strlen") {
		t.Error("the selected area is missing strlen")
	}
	for _, name := range []string{"array_map", "json_encode", "ob_start"} {
		if narrow.FunctionExists(name) {
			t.Errorf("%s is installed outside the selected area", name)
		}
	}

	stdlib.RegisterFS(narrow, ".")
	for _, name := range []string{"file_get_contents", "fopen", "unlink"} {
		if narrow.FunctionExists(name) {
			t.Errorf("RegisterFS defined %s outside the selected area", name)
		}
	}

	full := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(full)
	for _, name := range []string{"strlen", "array_map", "json_encode", "ob_start"} {
		if !full.FunctionExists(name) {
			t.Errorf("the default runtime lacks %s", name)
		}
	}
}
