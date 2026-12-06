package autoload_test

import (
	"path/filepath"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/autoload"
)

// TestScanReadsTokenFallback covers the scan of a file the parser refuses:
// the class names come from the tokenizer instead.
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
