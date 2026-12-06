package usecmd_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	pkg "github.com/titpetric/phpscript/toolchain/usecmd"
)

func TestNewCommand(t *testing.T) {
	command := pkg.NewCommand(nil, &flags.Options{})
	if command.Name != "use" || command.Title != pkg.Name || command.Run == nil {
		t.Fatalf("command = %+v", command)
	}
	if command.Bind != nil {
		t.Error("use binds a flag; the sum path and ext directory are fixed")
	}
}

// TestRunValidation covers the command's argument and code-root checks through
// the one call the command makes: a bad invocation answers an error and the
// command accepts a directory inside the working directory.
func TestRunValidation(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("app", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("file.php", []byte("<?php\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		args []string
		ok   bool
	}{
		{nil, false},
		{[]string{"use"}, false},
		{[]string{"code"}, false},
		{[]string{"code", "a", "b"}, false},
		{[]string{"code", "app"}, true},
		{[]string{"code", "./app"}, true},
		{[]string{"code", "file.php"}, false},
		{[]string{"code", "missing"}, false},
		{[]string{"code", ".."}, false},
		{[]string{"code", filepath.Join(dir, "app")}, false},
	} {
		err := pkg.Run(context.Background(), tc.args)
		if tc.ok && err != nil {
			t.Errorf("Run(%v) = %v, want the directory accepted", tc.args, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("Run(%v) answered nil, want an error", tc.args)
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
	if err := pkg.Run(context.Background(), []string{"code", "./app"}); err != nil {
		t.Fatal(err)
	}
	if err := pkg.Run(context.Background(), []string{"code", "app"}); err != nil {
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

	// The run leaves a map that resolves the class both ways consumers read it.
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
