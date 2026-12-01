// Package usecmd implements phpscript use.
package usecmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/titpetric/cli"

	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/toolchain/internal/autoload"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

// Name is the command title.
const Name = "Use a local code path"

// NewCommand wires phpscript use.
func NewCommand(_ *config.Config, _ *flags.Options) *cli.Command {
	return &cli.Command{
		Name:  "use",
		Title: Name,
		Run: func(ctx context.Context, args []string) error {
			return Run(ctx, args)
		},
	}
}

// Run records a local code root and rewrites the class map over every root.
func Run(_ context.Context, args []string) error {
	if len(args) != 2 || args[0] != "code" {
		return errors.New("usage: phpscript use code <path>")
	}
	root, err := codeRoot(args[1])
	if err != nil {
		return err
	}
	sum, err := sumfile.Load("phpscript.sum")
	if err != nil {
		return err
	}
	sum.Add(sumfile.Package{Reference: root, VCS: sumfile.VCSLocal})
	if err := sum.Save("phpscript.sum"); err != nil {
		return err
	}
	count, err := autoload.WriteRoots(".", "ext", sum.LocalRoots())
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "using code %s\nwrote autoload.php with %d classes\n", root, count)
	return nil
}

// codeRoot cleans a path and refuses one outside the working directory.
func codeRoot(path string) (string, error) {
	clean := filepath.ToSlash(filepath.Clean(path))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || filepath.IsAbs(path) {
		return "", fmt.Errorf("use code %q: want a directory inside the working directory", path)
	}
	info, err := os.Stat(clean)
	if err != nil {
		return "", fmt.Errorf("use code %q: %w", path, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("use code %q: not a directory", path)
	}
	return clean, nil
}
