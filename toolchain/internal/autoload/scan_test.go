package autoload

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScan(t *testing.T) {
	ext := t.TempDir()
	writeFile(t, filepath.Join(ext, "acme", "Thing.php"), "<?php\n\nnamespace Acme;\n\nclass Thing {}\n")
	writeFile(t, filepath.Join(ext, "acme", "Hook.php"), "<?php\n\nnamespace Acme;\n\ninterface Hook {}\n")
	writeFile(t, filepath.Join(ext, "legacy", "Legacy.php"), "<?php\n\nnamespace Legacy;\n\ntrait Legacy {}\n")
	writeFile(t, filepath.Join(ext, "autoload.php"), "<?php\n\nclass Map {}\n")

	classes, err := Scan(ext)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"acme\\thing":     "acme/Thing.php",
		"acme\\hook":      "acme/Hook.php",
		"legacy\\legacy":  "legacy/Legacy.php",
	}
	for name, file := range want {
		if classes[name] != file {
			t.Errorf("classes[%q] = %q, want %q", name, classes[name], file)
		}
	}
	if _, ok := classes["map"]; ok {
		t.Fatal("the generated autoload file was scanned")
	}
}

func TestScanMissingDir(t *testing.T) {
	classes, err := Scan(filepath.Join(t.TempDir(), "missing"))
	if err != nil || len(classes) != 0 {
		t.Fatalf("scan = %v, %v", classes, err)
	}
}
