//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/toolchain/installcmd"
	pkg "github.com/titpetric/phpscript/toolchain/updatecmd"
)

func TestUpdateRunGit(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	opts := pkg.Options{Sum: filepath.Join(dir, "phpscript.sum"), Ext: filepath.Join(dir, "ext")}
	var out bytes.Buffer
	opts.Out = &out
	if err := installcmd.Run(context.Background(), installcmd.Options{Sum: opts.Sum, Ext: opts.Ext, Out: &out}, readReferences(t)); err != nil {
		t.Fatal(err)
	}
	installed := readSum(t, opts.Sum)
	out.Reset()

	if err := pkg.Run(context.Background(), opts, nil); err != nil {
		t.Fatal(err)
	}
	for reference := range installed {
		if !strings.Contains(out.String(), reference+" is up to date") {
			t.Fatalf("output = %q, want %s up to date", out.String(), reference)
		}
	}
}
