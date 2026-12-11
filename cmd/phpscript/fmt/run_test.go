package fmt_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/fmt"
)

func TestNewCommand(t *testing.T) {
	t.Parallel()
	command := pkg.NewCommand(nil, nil)

	if command.Name != "fmt" {
		t.Errorf("Name = %q, want %q", command.Name, "fmt")
	}
	if command.Title != pkg.Name {
		t.Errorf("Title = %q, want %q", command.Title, pkg.Name)
	}
	if command.Bind == nil {
		t.Fatal("Bind is nil, want the --list flag")
	}

	flags := pflag.NewFlagSet("fmt", pflag.ContinueOnError)
	command.Bind(flags)

	list := flags.Lookup("list")
	if list == nil {
		t.Fatal("--list is not bound")
	}
	if list.Shorthand != "l" {
		t.Errorf("--list shorthand = %q, want %q", list.Shorthand, "l")
	}
	if list.DefValue != "false" {
		t.Errorf("--list default = %q, want false: a bare fmt rewrites", list.DefValue)
	}
}

func TestRun(t *testing.T) {
	const unformatted = "<?php\nif (true) {\n  echo 1;\n}"

	for _, test := range []struct {
		name        string
		list        bool
		wantRewrite bool
	}{
		{name: "rewrite", wantRewrite: true},
		{name: "list", list: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			script := filepath.Join(t.TempDir(), "index.php")
			if err := os.WriteFile(script, []byte(unformatted), 0o644); err != nil {
				t.Fatal(err)
			}

			out := captureStdio(t, func() {
				if err := pkg.Run([]string{script}, test.list); err != nil {
					t.Fatalf("Run: %v", err)
				}
			})
			if !strings.Contains(out.stdout, script) {
				t.Errorf("stdout does not name the file:\n%s", out.stdout)
			}

			after, err := os.ReadFile(script)
			if err != nil {
				t.Fatal(err)
			}
			rewritten := string(after) != unformatted
			if rewritten != test.wantRewrite {
				t.Errorf("file rewritten = %t, want %t:\n%q", rewritten, test.wantRewrite, after)
			}
			if test.wantRewrite && !strings.HasSuffix(string(after), "}\n") {
				t.Errorf("formatted file does not end in a newline:\n%q", after)
			}
		})
	}
}

func TestRunReportsSkippedFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	broken := filepath.Join(dir, "broken.php")
	if err := os.WriteFile(broken, []byte("<?php class Foo {"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.php"), []byte("<?php\nif (true) {\n  echo 1;\n}"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := captureStdio(t, func() {
		if err := pkg.Run([]string{dir}, false); err != nil {
			t.Fatalf("Run: %v", err)
		}
	})

	if !strings.Contains(out.stderr, "skipped "+broken) {
		t.Errorf("stderr does not report the skipped file:\n%s", out.stderr)
	}
	if !strings.Contains(out.stdout, filepath.Join(dir, "ok.php")) {
		t.Errorf("the file beside it was not formatted:\n%s", out.stdout)
	}
	after, err := os.ReadFile(broken)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != "<?php class Foo {" {
		t.Errorf("the skipped file was rewritten:\n%q", after)
	}
}

type captured struct {
	stdout string
	stderr string
}

func captureStdio(t *testing.T, fn func()) captured {
	t.Helper()

	savedOut, savedErr := os.Stdout, os.Stderr
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = outW, errW
	fn()
	outW.Close()
	errW.Close()
	os.Stdout, os.Stderr = savedOut, savedErr

	var stdout, stderr bytes.Buffer
	if _, err := io.Copy(&stdout, outR); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(&stderr, errR); err != nil {
		t.Fatal(err)
	}
	return captured{stdout: stdout.String(), stderr: stderr.String()}
}
