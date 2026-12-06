package formatter_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/titpetric/phpscript/formatter"
)

// write puts src in a temporary directory and returns the path. Each case
// formats a separate file; no case sees another one's rewrite.
func write(t *testing.T, name, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestFile covers the rewrite and its report. The formatter writes an
// unformatted file back and calls it changed. A formatted file stays untouched,
// reported unchanged. A caller running this across a tree counts the second
// result to decide whether anything moved. A refused file stays byte for byte
// unchanged and answers a *SkipError naming it, while a path that is not there
// answers the read error unchanged.
func TestFile(t *testing.T) {
	t.Parallel()

	t.Run("rewrites an unformatted file", func(t *testing.T) {
		t.Parallel()
		path := write(t, "index.php", "<?php\nif($a){echo 1;}\n")

		changed, err := formatter.File(path)
		if err != nil {
			t.Fatalf("File: %v", err)
		}
		if !changed {
			t.Error("File reported no change for a file that was not formatted")
		}

		formatted, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		want, err := formatter.Source("<?php\nif($a){echo 1;}\n")
		if err != nil {
			t.Fatal(err)
		}
		if string(formatted) != want {
			t.Errorf("the file holds %q, want %q", formatted, want)
		}

		// A second pass over the same file changes nothing and a formatter run
		// in a pipeline reports a clean tree on the run after the one that
		// fixed it.
		changed, err = formatter.File(path)
		if err != nil {
			t.Fatalf("File: %v", err)
		}
		if changed {
			t.Error("File reported a change on a file it had already formatted")
		}
	})

	t.Run("skips a file it cannot parse", func(t *testing.T) {
		t.Parallel()
		source := "<?php\nfunction broken( {\n"
		path := write(t, "broken.php", source)

		changed, err := formatter.File(path)
		if changed {
			t.Error("File reported a change for a file it refused")
		}

		var skip *formatter.SkipError
		if !errors.As(err, &skip) {
			t.Fatalf("File returned %v, want a *SkipError", err)
		}
		if skip.Path != path {
			t.Errorf("the error names %q, want %q", skip.Path, path)
		}

		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(after) != source {
			t.Errorf("the refused file now holds %q, want the source untouched", after)
		}
	})

	t.Run("reports a missing path", func(t *testing.T) {
		t.Parallel()
		changed, err := formatter.File(filepath.Join(t.TempDir(), "absent.php"))
		if changed {
			t.Error("File reported a change for a path that is not there")
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("File returned %v, want a missing file error", err)
		}

		var skip *formatter.SkipError
		if errors.As(err, &skip) {
			t.Error("a read failure was reported as a skipped file")
		}
	})
}
