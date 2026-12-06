package installcmd_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/cmd/phpscript/helpdocs"
	"github.com/titpetric/phpscript/internal/flags"
	pkg "github.com/titpetric/phpscript/toolchain/installcmd"
	"github.com/titpetric/phpscript/toolchain/internal/autoload"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

func packTGZ(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Typeflag: tar.TypeReg, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestNewCommand(t *testing.T) {
	command := pkg.NewCommand(nil, &flags.Options{})
	if command.Name != "install" || command.Title != pkg.Name || command.Run == nil || command.Bind == nil {
		t.Fatalf("command = %+v", command)
	}
	set := helpdocs.NewFlagSet("install")
	command.Bind(set)
	for _, name := range []string{"sum", "ext"} {
		if set.Lookup(name) == nil {
			t.Errorf("--%s is not bound", name)
		}
	}
}

func TestRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body := packTGZ(t, map[string]string{
		"app-1.0.0/index.php":           "hello",
		"app-1.0.0/code/Acme/Thing.php": "<?php\n\nnamespace Acme;\n\nclass Thing {}\n",
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	var out bytes.Buffer
	opts.Out = &out
	if err := pkg.Run(context.Background(), opts, []string{srv.URL + "/acme/app.tgz?token=x"}); err != nil {
		t.Fatal(err)
	}

	sum, err := sumfile.Load(opts.Sum)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.TrimPrefix(srv.URL, "http://") + "/acme/app"
	if len(sum.Packages) != 1 || sum.Packages[0].Reference != want || sum.Packages[0].VCSRef == "" {
		t.Fatalf("sum = %+v", sum.Packages)
	}
	data, err := os.ReadFile(filepath.Join(opts.Ext, "autoload.php"))
	if err != nil || !strings.Contains(string(data), "'acme\\\\thing' => '") {
		t.Fatalf("autoload = %q, %v", data, err)
	}
	if !strings.Contains(out.String(), "installed "+want) {
		t.Fatalf("output = %q", out.String())
	}
}

// TestRunLocalRoots covers a sum that already names a local root: the install
// keeps it in the class map beside the fetched package.
func TestRunLocalRoots(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	body := packTGZ(t, map[string]string{
		"app-1.0.0/code/Acme/Thing.php": "<?php\n\nnamespace Acme;\n\nclass Thing {}\n",
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir("code", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("code", "Thing.php"), []byte("<?php\n\nnamespace App;\n\nclass Thing {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := &sumfile.File{Packages: []sumfile.Package{{Reference: "code", VCS: sumfile.VCSLocal}}}
	if err := sum.Save("phpscript.sum"); err != nil {
		t.Fatal(err)
	}

	opts := pkg.Options{Sum: "phpscript.sum", Ext: "ext", Out: &bytes.Buffer{}}
	if err := pkg.Run(context.Background(), opts, []string{srv.URL + "/acme/app.tgz"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := sumfile.Load(opts.Sum)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Packages) != 2 {
		t.Fatalf("sum = %+v, want the local root and the install", loaded.Packages)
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
	if document.Classes["app\\thing"] != "code/Thing.php" || document.Classes["acme\\thing"] == "" {
		t.Fatalf("classes = %v, want the local root and the install", document.Classes)
	}
}

// readReferences loads the testdata case, one reference per line.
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

// TestRunGit covers both hosts and both reference shapes end to end. It
// reaches the remotes only when the environment names them.
func TestRunGit(t *testing.T) {
	if os.Getenv("PHPScript_TEST_TOOLCHAIN") == "" {
		t.Skip("set PHPScript_TEST_TOOLCHAIN=1 to reach the remotes")
	}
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

func TestRunUsage(t *testing.T) {
	if err := pkg.Run(context.Background(), pkg.Options{Out: &bytes.Buffer{}}, nil); err == nil {
		t.Fatal("no reference answered no error")
	}
}
