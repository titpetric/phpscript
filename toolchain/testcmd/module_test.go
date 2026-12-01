package testcmd_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/phpscript/toolchain/testcmd"
)

// writeModule fills a temporary tree with one passing fixture at its root and
// one below it.
func writeModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"top.phpt":         "name: top\ndescription: A fixture at the module root.\n---\n<?php echo \"ok\";\n---\nok\n",
		"nested/deep.phpt": "name: deep\ndescription: A fixture below the module root.\n---\n<?php echo \"ok\";\n---\nok\n",
	}
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// TestNew covers the module bound to an fs.FS.
func TestNew(t *testing.T) {
	mod := testcmd.New(os.DirFS(writeModule(t)))
	if mod == nil {
		t.Fatal("New answered nothing")
	}
	if err := mod.Run(context.Background(), []string{"top.phpt"}, testcmd.Options{}); err != nil {
		t.Fatalf("run: %v", err)
	}
}

// TestModule_Run covers the recursive discovery and the paths, which are
// relative to the module root.
func TestModule_Run(t *testing.T) {
	mod := testcmd.New(os.DirFS(writeModule(t)))
	if err := mod.Run(context.Background(), []string{"./..."}, testcmd.Options{}); err != nil {
		t.Fatalf("run: %v", err)
	}
	if err := mod.Run(context.Background(), []string{"missing/..."}, testcmd.Options{}); err == nil {
		t.Fatal("a path outside the tree answered no error")
	}
}
