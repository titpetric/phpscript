package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if err := Extract(body, dst); err != nil {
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

func TestExtractRefusesEscape(t *testing.T) {
	body := tgz(t, map[string]string{"../evil": "x"})
	if err := Extract(body, t.TempDir()); err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("extract error = %v, want an escape refusal", err)
	}
}
