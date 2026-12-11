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
	auth "github.com/titpetric/phpscript/stdlib/ps"
)

const bcryptLine = "admin:$2y$04$j1zOEFHUWgLb8D1SytMeoeFw/s1.z5eOLow3m0r25ypMopsjEbQGW"

func runAuth(t *testing.T, root, source string) (string, error) {
	t.Helper()

	prog, err := parser.Parse(source)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	stdlib.RegisterFS(rt, root)
	err = rt.Run(prog)
	return out.String(), err
}

func write(t *testing.T, name string, lines ...string) string {
	t.Helper()

	root := t.TempDir()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRegisterReadsTheDefaultFile(t *testing.T) {
	t.Parallel()

	root := write(t, auth.DefaultPasswordFile, bcryptLine)
	out, err := runAuth(t, root, `<?php
$users = new Auth\Storage\PasswordFile;
var_dump($users->exists());
$user = $users->authenticate("admin", "hunter2hunter2");
echo $user->get_id(), " ", $user, "\n";
var_dump($users->authenticate("admin", "wrong"));
`)
	if err != nil {
		t.Fatalf("run: %v (output %q)", err, out)
	}

	want := "bool(true)\n4CD5VEBDA10GAVVT88QN6YW5EZ admin\nNULL\n"
	if out != want {
		t.Errorf("printed %q, want %q", out, want)
	}
}

func TestRegisterAuthRoot(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, spelled, at string }{
		{name: "relative", spelled: "users.htpasswd", at: "users.htpasswd"},
		{name: "absolute names the root", spelled: "/users.htpasswd", at: "users.htpasswd"},
		{name: "climbing is clamped", spelled: "../../users.htpasswd", at: "users.htpasswd"},
		{name: "nested", spelled: "config/users", at: filepath.Join("config", "users")},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			prog, err := parser.Parse(`<?php
$users = new Auth\Storage\PasswordFile(` + strconv.Quote(test.spelled) + `);
echo $users->authenticate("admin", "hunter2hunter2");
`)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}

			var out strings.Builder
			rt := testutil.Runtime(t, &out, runner.Options{})
			auth.RegisterAuthRoot(rt, write(t, test.at, bcryptLine))
			if err := rt.Run(prog); err != nil {
				t.Fatalf("run: %v (output %q)", err, out.String())
			}
			if out.String() != "admin" {
				t.Errorf("printed %q, want admin", out.String())
			}
		})
	}
}

func TestRegisterMissingFile(t *testing.T) {
	t.Parallel()

	out, err := runAuth(t, t.TempDir(), `<?php
$users = new Auth\Storage\PasswordFile;
var_dump($users->exists());
try {
	$users->authenticate("admin", "hunter2hunter2");
} catch (Throwable $e) {
	echo "refused\n";
}
`)
	if err != nil {
		t.Fatalf("run: %v (output %q)", err, out)
	}
	if want := "bool(false)\nrefused\n"; out != want {
		t.Errorf("printed %q, want %q", out, want)
	}
}

func TestRegisterRefusesAFileItCannotRead(t *testing.T) {
	t.Parallel()

	root := write(t, auth.DefaultPasswordFile, bcryptLine, "reader:plaintext")
	out, err := runAuth(t, root, `<?php
try {
	new Auth\Storage\PasswordFile;
} catch (Throwable $e) {
	echo $e->getMessage(), "\n";
}
`)
	if err != nil {
		t.Fatalf("run: %v (output %q)", err, out)
	}
	if !strings.Contains(out, "line 2") || !strings.Contains(out, "unreadable password hash") {
		t.Errorf("printed %q, want the line and what to write instead", out)
	}
}

func TestRegisterIsTheProcessRoot(t *testing.T) {
	t.Chdir(write(t, auth.DefaultPasswordFile, bcryptLine))

	prog, err := parser.Parse(`<?php
$users = new Auth\Storage\PasswordFile;
echo $users->authenticate("admin", "hunter2hunter2");
`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	auth.RegisterAuth(rt)
	if err := rt.Run(prog); err != nil {
		t.Fatalf("run: %v (output %q)", err, out.String())
	}
	if out.String() != "admin" {
		t.Errorf("printed %q, want admin", out.String())
	}
}
