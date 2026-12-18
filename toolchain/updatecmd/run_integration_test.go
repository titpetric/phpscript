//go:build integration

package updatecmd_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	"github.com/titpetric/phpscript/toolchain/internal/vendoring"
	pkg "github.com/titpetric/phpscript/toolchain/updatecmd"
)

func readReferences(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/toolchain/references.txt")
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			refs = append(refs, line)
		}
	}
	if len(refs) == 0 {
		t.Fatal("the case names no reference")
	}
	return refs
}

func TestRunGit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	ext := filepath.Join(dir, "ext")

	sum := &sumfile.File{}
	for _, ref := range readReferences(t) {
		entry, err := vendoring.Install(context.Background(), ext, ref)
		if err != nil {
			t.Fatalf("install %s: %v", ref, err)
		}
		sum.Add(entry)
	}
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: ext}
	if err := sum.Save(opts.Sum); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, nil); err != nil {
		t.Fatal(err)
	}
	for _, entry := range sum.Packages {
		if !strings.Contains(out.String(), entry.Reference+" is up to date") {
			t.Fatalf("output = %q, want %s up to date", out.String(), entry.Reference)
		}
	}
}
