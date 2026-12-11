package autoload_test

import (
	"path/filepath"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/autoload"
)

func TestScanReadsTokenFallback(t *testing.T) {
	ext := t.TempDir()
	writeFile(t, filepath.Join(ext, "legacy.php"), "<?php\n\nnamespace Legacy;\n\ntrait Old {}\n")

	classes, err := pkg.Scan(ext)
	if err != nil {
		t.Fatal(err)
	}
	if got := classes["legacy\\old"]; got != "legacy.php" {
		t.Fatalf("legacy\\old = %q, want legacy.php", got)
	}
}
