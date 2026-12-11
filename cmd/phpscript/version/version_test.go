package version_test

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/version"
)

func TestRun(t *testing.T) {
	t.Run("unknown fields are dropped", func(t *testing.T) {
		out := render(t, pkg.Info{Version: "dev", Commit: "unknown", CommitTime: "unknown", Branch: "unknown"})

		if !strings.Contains(out, "  Version:     dev\n") {
			t.Errorf("the version line is missing:\n%s", out)
		}
		for _, label := range []string{"  Commit:", "  CommitTime:", "  Branch:"} {
			if strings.Contains(out, label) {
				t.Errorf("%q is printed for an unknown value:\n%s", label, out)
			}
		}
	})

	t.Run("vcs block", func(t *testing.T) {
		out := render(t, pkg.Info{
			Version:    "1.4.0",
			Commit:     "4d681de0a1b2c3d4e5f60718293a4b5c6d7e8f90",
			CommitTime: "2026-10-09T11:02:17Z",
			Branch:     "main",
		})

		for _, want := range []string{
			"  Version:     1.4.0\n",
			"  Commit:      4d681de0a1b2\n",
			"  CommitTime:  2026-10-09T11:02:17Z\n",
			"  Branch:      main\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output does not contain %q:\n%s", want, out)
			}
		}
		if strings.Contains(out, "4d681de0a1b2c") {
			t.Errorf("the commit was printed past twelve characters:\n%s", out)
		}

		short := render(t, pkg.Info{Version: "1.4.0", Commit: "4d681de", CommitTime: "unknown", Branch: "unknown"})
		if !strings.Contains(short, "  Commit:      4d681de\n") {
			t.Errorf("a short commit was not printed whole:\n%s", short)
		}
	})
}

func TestNewCommand(t *testing.T) {
	command := pkg.NewCommand(nil, nil)

	if command.Name != "version" {
		t.Errorf("Name = %q, want %q", command.Name, "version")
	}
	if command.Title != pkg.Name {
		t.Errorf("Title = %q, want %q", command.Title, pkg.Name)
	}
	if command.Bind != nil {
		t.Error("Bind is set, want nil: the version command declares no flags")
	}

	saved := pkg.Build
	t.Cleanup(func() { pkg.Build = saved })
	pkg.Build = pkg.Info{Version: "9.9.9", Commit: "unknown", CommitTime: "unknown", Branch: "unknown"}

	out := captureStdout(t, func() {
		if err := command.Run(t.Context(), nil); err != nil {
			t.Fatalf("Run: %v", err)
		}
	})
	if !strings.Contains(out, "  Version:     9.9.9\n") {
		t.Errorf("the command did not print the recorded build:\n%s", out)
	}
}

func render(t *testing.T, info pkg.Info) string {
	t.Helper()

	return captureStdout(t, func() {
		if err := pkg.Run(info); err != nil {
			t.Fatalf("Run: %v", err)
		}
	})
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	saved := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	fn()
	writer.Close()
	os.Stdout = saved

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
