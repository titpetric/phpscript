package autoload_test

import (
	"os"
	"path/filepath"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/autoload"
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
	writeFile(t, filepath.Join(ext, "bundled", "autoload.php"), "<?php\n\nnamespace Bundled;\n\nclass Helper {}\n")

	classes, err := pkg.Scan(ext)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"acme\\thing":     "acme/Thing.php",
		"acme\\hook":      "acme/Hook.php",
		"legacy\\legacy":  "legacy/Legacy.php",
		"bundled\\helper": "bundled/autoload.php",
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

// TestScanRoots covers several roots under one base: values are base-relative
// and the first root declaring a name wins.
func TestScanRoots(t *testing.T) {
	base := t.TempDir()
	writeFile(t, filepath.Join(base, "app", "Thing.php"), "<?php\n\nnamespace Acme;\n\nclass Thing {}\n")
	writeFile(t, filepath.Join(base, "ext", "acme", "Thing.php"), "<?php\n\nnamespace Acme;\n\nclass Thing {}\n")
	writeFile(t, filepath.Join(base, "ext", "acme", "Hook.php"), "<?php\n\nnamespace Acme;\n\ninterface Hook {}\n")

	classes, err := pkg.ScanRoots(base, []string{filepath.Join(base, "app"), filepath.Join(base, "ext")})
	if err != nil {
		t.Fatal(err)
	}
	if got := classes["acme\\thing"]; got != "app/Thing.php" {
		t.Errorf("acme\\thing = %q, want the first root's file", got)
	}
	if got := classes["acme\\hook"]; got != "ext/acme/Hook.php" {
		t.Errorf("acme\\hook = %q, want ext/acme/Hook.php", got)
	}
}

func TestScanNestedDeclarations(t *testing.T) {
	ext := t.TempDir()
	writeFile(t, filepath.Join(ext, "nested.php"), `<?php

for ($i = 0; $i < 1; $i++) {
	class ForClass {}
}

foreach ([1] as $value) {
	class EachClass {}
}

try {
	class TryClass {}
} catch (Exception $e) {
	class CatchClass {}
}

switch (1) {
case 1:
	class CaseClass {}
	break;
default:
	class DefaultClass {}
}

do {
	class DoClass {}
} while (false);

while (false) {
	class WhileClass {}
}

function factory()
{
	class InnerClass {}
}
`)
	classes, err := pkg.Scan(ext)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"forclass", "eachclass", "tryclass", "catchclass",
		"caseclass", "defaultclass", "doclass", "whileclass", "innerclass",
	} {
		if classes[name] != "nested.php" {
			t.Errorf("classes[%q] = %q, want nested.php", name, classes[name])
		}
	}
}

func TestScanSkipsSymlinks(t *testing.T) {
	ext := t.TempDir()
	writeFile(t, filepath.Join(ext, "real.php"), "<?php\n\nclass Real {}\n")
	if err := os.Symlink(filepath.Join(ext, "real.php"), filepath.Join(ext, "link.php")); err != nil {
		t.Skip("symlinks are not available: " + err.Error())
	}
	classes, err := pkg.Scan(ext)
	if err != nil {
		t.Fatal(err)
	}
	if classes["real"] != "real.php" {
		t.Fatalf("classes = %v, want the regular file", classes)
	}
}

func TestScanMissingDir(t *testing.T) {
	classes, err := pkg.Scan(filepath.Join(t.TempDir(), "missing"))
	if err != nil || len(classes) != 0 {
		t.Fatalf("scan = %v, %v", classes, err)
	}
}
