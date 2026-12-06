package archive_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/archive"
)

func tgz(t *testing.T, files map[string]string) []byte {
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

func TestExtract(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "app")
	body := tgz(t, map[string]string{
		"app-1.0.0/index.php":     "hello",
		"app-1.0.0/lib/support/x": "x",
	})
	if err := pkg.Extract(body, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "index.php"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("index = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "lib", "support", "x")); err != nil {
		t.Fatal(err)
	}
}

func TestExtractStripsDirEntry(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "app-1.0.0/", Mode: 0o755, Typeflag: tar.TypeDir}); err != nil {
		t.Fatal(err)
	}
	if err := tw.WriteHeader(&tar.Header{Name: "app-1.0.0/index.php", Mode: 0o755, Size: 5, Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "app")
	if err := pkg.Extract(buf.Bytes(), dst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "index.php")); err != nil {
		t.Fatalf("index: %v", err)
	}
}

func TestExtractFlatKeepsTopDir(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "app")
	body := tgz(t, map[string]string{"app-1.0.0/index.php": "hello"})
	if err := pkg.ExtractFlat(body, dst); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "app-1.0.0", "index.php")); err != nil {
		t.Fatalf("index: %v", err)
	}
}

func TestExtractKeepsTwoTopDirs(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "app")
	body := tgz(t, map[string]string{"one/a.txt": "a", "two/b.txt": "b"})
	if err := pkg.Extract(body, dst); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one/a.txt", "two/b.txt"} {
		if _, err := os.Stat(filepath.Join(dst, filepath.FromSlash(name))); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestExtractRefusesEscape(t *testing.T) {
	body := tgz(t, map[string]string{"../evil": "x"})
	if err := pkg.Extract(body, t.TempDir()); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("extract error = %v, want an escape refusal", err)
	}
}

func symlinkTGZ(t *testing.T, link string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, header := range []*tar.Header{
		{Name: "app-1.0.0/index.php", Mode: 0o755, Size: 5, Typeflag: tar.TypeReg},
		{Name: "app-1.0.0/link.php", Mode: 0o777, Typeflag: tar.TypeSymlink, Linkname: link},
	} {
		if err := tw.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if header.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte("hello")); err != nil {
				t.Fatal(err)
			}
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

func TestExtractSymlink(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "app")
	if err := pkg.Extract(symlinkTGZ(t, "index.php"), dst); err != nil {
		t.Fatal(err)
	}
	target, err := os.Readlink(filepath.Join(dst, "link.php"))
	if err != nil || target != "index.php" {
		t.Fatalf("link = %q, %v", target, err)
	}
}

func TestExtractRefusesEscapingSymlink(t *testing.T) {
	err := pkg.Extract(symlinkTGZ(t, "../outside"), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("extract error = %v, want an escape refusal", err)
	}
}
