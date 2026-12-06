package run_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/run"
	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/flags"
)

// TestNewCommand covers the constructor's captured state. The configuration
// arrives as a pointer; one signature covers all nine commands. This one
// reads the value; a nil pointer must resolve to the zero configuration
// before the Run closure captures it. Flags come from the shared set: a run takes a
// script path plus the shared flags.
func TestNewCommand(t *testing.T) {
	t.Parallel()
	command := pkg.NewCommand(nil, &flags.Options{})

	if command.Name != "run" {
		t.Errorf("Name = %q, want %q", command.Name, "run")
	}
	if command.Title != pkg.Name {
		t.Errorf("Title = %q, want %q", command.Title, pkg.Name)
	}
	if command.Bind != nil {
		t.Error("Bind is set, want nil: run declares no flags of its own")
	}
	if err := command.Run(context.Background(), nil); err == nil {
		t.Error("Run with no arguments = nil, want the usage error")
	}
}

// TestRun covers one generation of the loop: Run reads the script, builds the
// runtime around the program, and writes output to os.Stdout. The run returns
// once the script ends. No SIGHUP arrived; no reload is pending.
func TestRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.php"), []byte("<?php echo \"from the script\\n\";\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	saved := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	runErr := pkg.Run(context.Background(), []string{"hello.php"}, config.Value(nil), &flags.Options{})
	writer.Close()
	os.Stdout = saved
	if runErr != nil {
		t.Fatalf("Run: %v", runErr)
	}

	var out bytes.Buffer
	if _, err := io.Copy(&out, reader); err != nil {
		t.Fatal(err)
	}
	if out.String() != "from the script\n" {
		t.Errorf("script output = %q, want %q", out.String(), "from the script\n")
	}

	if err := pkg.Run(context.Background(), nil, config.Value(nil), &flags.Options{}); err == nil {
		t.Error("Run with no arguments = nil, want the usage error")
	}
}
