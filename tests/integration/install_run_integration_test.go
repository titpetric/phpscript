//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"

	pkg "github.com/titpetric/phpscript/toolchain/installcmd"
)

type sumEntry struct {
	Reference string `yaml:"reference"`
	VCS       string `yaml:"vcs"`
	VCSPath   string `yaml:"vcs_path"`
	VCSRef    string `yaml:"vcs_ref"`
}

func readSum(t *testing.T, path string) map[string]sumEntry {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Packages []sumEntry `yaml:"packages"`
	}
	if err := yaml.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	entries := map[string]sumEntry{}
	for _, entry := range document.Packages {
		entries[entry.Reference] = entry
	}
	return entries
}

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

func TestInstallRunGit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, readReferences(t)); err != nil {
		t.Fatal(err)
	}

	installed := readSum(t, opts.Sum)
	minitpl := installed["github.com/titpetric/minitpl"]
	if minitpl.VCS != "git" || minitpl.VCSPath != "code" || !strings.HasPrefix(minitpl.VCSRef, "v") {
		t.Fatalf("minitpl = %+v, want a release tag and the code path", minitpl)
	}
	mdedit := installed["git.cdn.si/titpetric/mdedit"]
	if mdedit.VCS != "git" || mdedit.VCSPath != "." || !strings.HasPrefix(mdedit.VCSRef, "v") {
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

	data, err := os.ReadFile(filepath.Join(opts.Ext, "autoload.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Classes map[string]string `json:"classes"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if document.Classes["minitpl\\compiler"] == "" || document.Classes["mdedit"] == "" {
		t.Fatalf("classes = %v, want both packages", document.Classes)
	}
	if !strings.Contains(out.String(), "wrote autoload.php with") {
		t.Fatalf("output = %q", out.String())
	}
}
