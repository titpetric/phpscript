package installcmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/cmd/phpscript/helpdocs"
	"github.com/titpetric/phpscript/internal/flags"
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
	command := NewCommand(nil, &flags.Options{})
	if command.Name != "install" || command.Title != Name || command.Run == nil || command.Bind == nil {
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
	opts := Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	var out bytes.Buffer
	opts.Out = &out
	if err := Run(context.Background(), opts, []string{srv.URL + "/acme/app.tgz?token=x"}); err != nil {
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

func TestRunUsage(t *testing.T) {
	if err := Run(context.Background(), Options{Out: &bytes.Buffer{}}, nil); err == nil {
		t.Fatal("no reference answered no error")
	}
}
