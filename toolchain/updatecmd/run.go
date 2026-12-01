// Package updatecmd implements phpscript update.
package updatecmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/titpetric/cli"

	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/toolchain/internal/autoload"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
	"github.com/titpetric/phpscript/toolchain/internal/vendor"
)

// Name is the command title.
const Name = "Update the packages in ext"

// Options holds the update flags.
type Options struct {
	Sum string
	Ext string
	Out io.Writer
}

// NewCommand wires phpscript update.
func NewCommand(_ *config.Config, _ *flags.Options) *cli.Command {
	opts := Options{Sum: "phpscript.sum", Ext: "ext", Out: os.Stdout}
	return &cli.Command{
		Name:  "update",
		Title: Name,
		Bind: func(fs *cli.FlagSet) {
			fs.StringVar(&opts.Sum, "sum", "phpscript.sum", "Read and write this sum file")
			fs.StringVar(&opts.Ext, "ext", "ext", "Vendor packages below this directory")
		},
		Run: func(ctx context.Context, args []string) error {
			return Run(ctx, opts, args)
		},
	}
}

// Run re-resolves every package, or only those named, and rewrites the sum and autoload files.
func Run(ctx context.Context, opts Options, args []string) error {
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	sum, err := sumfile.Load(opts.Sum)
	if err != nil {
		return err
	}
	selected := selectPackages(sum.Packages, args)
	for _, pkg := range selected {
		updated, changed, err := vendor.Refresh(ctx, opts.Ext, pkg)
		if err != nil {
			return fmt.Errorf("update %s: %w", pkg.Reference, err)
		}
		if !changed {
			fmt.Fprintf(out, "%s is up to date\n", pkg.Reference)
			continue
		}
		sum.Add(updated)
		fmt.Fprintf(out, "updated %s to %s\n", pkg.Reference, updated.VCSRef)
	}
	if err := sum.Save(opts.Sum); err != nil {
		return err
	}
	classes, err := autoload.Scan(opts.Ext)
	if err != nil {
		return err
	}
	return autoload.Write(opts.Ext, classes)
}

// selectPackages filters by reference or reference/sub-path when args is not empty.
func selectPackages(packages []sumfile.Package, args []string) []sumfile.Package {
	if len(args) == 0 {
		return packages
	}
	selected := make([]sumfile.Package, 0, len(args))
	for _, pkg := range packages {
		for _, arg := range args {
			if pkg.Reference == arg || pkg.Reference+"/"+pkg.VCSPath == arg {
				selected = append(selected, pkg)
				break
			}
		}
	}
	return selected
}
