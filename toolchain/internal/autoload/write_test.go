package autoload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrite(t *testing.T) {
	ext := t.TempDir()
	classes := map[string]string{
		"acme\\thing": "acme/Thing.php",
		"acme\\hook":  "acme/Hook.php",
	}
	if err := Write(ext, classes); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(blocked, classes); err == nil {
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
