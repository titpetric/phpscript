package usecmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func TestNewCommand(t *testing.T) {
	command := NewCommand(nil, &flags.Options{})
	if command.Name != "use" || command.Title != Name || command.Run == nil {
		t.Fatalf("command = %+v", command)
	}
	if command.Bind != nil {
		t.Error("use binds a flag; the sum path and ext directory are fixed")
	}
}

func TestRunUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"use"}, {"code"}, {"code", "a", "b"}} {
		if err := Run(context.Background(), args); err == nil {
			t.Errorf("Run(%v) answered nil, want the usage error", args)
		}
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("app", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("app", "Thing.php"), []byte("<?php\n\nnamespace App;\n\nclass Thing {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Run(context.Background(), []string{"code", "./app"}); err != nil {
		t.Fatal(err)
	}
	if err := Run(context.Background(), []string{"code", "app"}); err != nil {
		t.Fatal(err)
	}
	sum, err := sumfile.Load("phpscript.sum")
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Packages) != 1 {
		t.Fatalf("packages = %+v, want one entry for ./app and app", sum.Packages)
	}
	if sum.Packages[0].Reference != "app" || sum.Packages[0].VCS != sumfile.VCSLocal {
		t.Errorf("package = %+v, want app as a local root", sum.Packages[0])
	}

	// The run leaves a map that resolves the class both ways it is consumed.
	data, err := os.ReadFile(filepath.Join("ext", "autoload.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Roots   []string          `json:"roots"`
		Classes map[string]string `json:"classes"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if document.Classes["app\\thing"] != "app/Thing.php" {
		t.Fatalf("classes = %v, want the local class", document.Classes)
	}
	php, err := os.ReadFile(filepath.Join("ext", "autoload.php"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(php), "'app\\\\thing' => 'app/Thing.php'") {
		t.Fatalf("autoload.php = %s", php)
	}
}

func TestCodeRoot(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("app", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("file.php", []byte("<?php\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		path string
		ok   bool
	}{
		{"app", true},
		{"./app", true},
		{"file.php", false},
		{"missing", false},
		{"..", false},
		{filepath.Join(dir, "app"), false},
	} {
		root, err := codeRoot(tc.path)
		if tc.ok && err != nil {
			t.Errorf("codeRoot(%q) = %v, want a root", tc.path, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("codeRoot(%q) = %q, want an error", tc.path, root)
		}
	}
}
