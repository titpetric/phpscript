package autoload_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/autoload"
)

func TestWrite(t *testing.T) {
	ext := t.TempDir()
	classes := map[string]string{
		"acme\\thing": "acme/Thing.php",
		"acme\\hook":  "acme/Hook.php",
	}
	if err := pkg.Write(ext, ext, classes, []string{ext}); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := pkg.Write(ext, blocked, classes, nil); err == nil {
		t.Fatal("a file in place of ext answered no error")
	}
	data, err := os.ReadFile(filepath.Join(ext, "autoload.php"))
	if err != nil {
		t.Fatal(err)
	}
	rendered := string(data)
	for _, want := range []string{
		"spl_autoload_register",
		"'acme\\\\thing' => 'acme/Thing.php'",
		"require __DIR__ . '/' . $classes[$name]",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("autoload is missing %q:\n%s", want, rendered)
		}
	}
}

// TestWriteRoots covers a local code root beside ext: both land in the map,
// paths are app-relative, and the PHP file reaches them through the ext dir.
func TestWriteRoots(t *testing.T) {
	app := t.TempDir()
	writeFile(t, filepath.Join(app, "app", "Thing.php"), "<?php\n\nnamespace App;\n\nclass Thing {}\n")
	writeFile(t, filepath.Join(app, "ext", "acme", "Hook.php"), "<?php\n\nnamespace Acme;\n\ninterface Hook {}\n")

	count, err := pkg.WriteRoots(app, "ext", []string{"app"})
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}

	var document struct {
		Roots   []string          `json:"roots"`
		Classes map[string]string `json:"classes"`
	}
	data, err := os.ReadFile(filepath.Join(app, "ext", "autoload.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if got := document.Classes["app\\thing"]; got != "app/Thing.php" {
		t.Errorf("app\\thing = %q, want app/Thing.php", got)
	}
	if got := document.Classes["acme\\hook"]; got != "ext/acme/Hook.php" {
		t.Errorf("acme\\hook = %q, want ext/acme/Hook.php", got)
	}
	if len(document.Roots) != 2 || document.Roots[0] != "app" || document.Roots[1] != "ext" {
		t.Errorf("roots = %v, want [app ext]", document.Roots)
	}

	php, err := os.ReadFile(filepath.Join(app, "ext", "autoload.php"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(php), "require __DIR__ . '/../' . $classes[$name]") {
		t.Errorf("autoload does not reach the app root:\n%s", php)
	}
}
