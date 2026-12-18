//go:build integration

package installcmd_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/installcmd"
	"github.com/titpetric/phpscript/toolchain/internal/autoload"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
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
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, readReferences(t)); err != nil {
		t.Fatal(err)
	}

	sum, err := sumfile.Load(opts.Sum)
	if err != nil {
		t.Fatal(err)
	}
	installed := map[string]sumfile.Package{}
	for _, entry := range sum.Packages {
		installed[entry.Reference] = entry
	}
	minitpl := installed["github.com/titpetric/minitpl"]
	if minitpl.VCS != sumfile.VCSGit || minitpl.VCSPath != "code" || !strings.HasPrefix(minitpl.VCSRef, "v") {
		t.Fatalf("minitpl = %+v, want a release tag and the code path", minitpl)
	}
	mdedit := installed["git.cdn.si/titpetric/mdedit"]
	if mdedit.VCS != sumfile.VCSGit || mdedit.VCSPath != "." || !strings.HasPrefix(mdedit.VCSRef, "v") {
		t.Fatalf("mdedit = %+v, want a release tag and the repository root", mdedit)
	}

	for _, path := range []string{
		filepath.Join(opts.Ext, "github.com", "titpetric", "minitpl", "code", "MiniTPL", "Compiler.php"),
		filepath.Join(opts.Ext, "git.cdn.si", "titpetric", "mdedit", "mdedit.php"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("vendored file: %v", err)
		}
	}

	classes, err := autoload.Scan(opts.Ext)
	if err != nil {
		t.Fatal(err)
	}
	if classes["minitpl\\compiler"] == "" || classes["mdedit"] == "" {
		t.Fatalf("classes = %v, want both packages", classes)
	}
	if !strings.Contains(out.String(), "wrote autoload.php with") {
		t.Fatalf("output = %q", out.String())
	}
}
