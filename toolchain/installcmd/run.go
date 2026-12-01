// Package installcmd implements phpscript install.
package installcmd

import (
	"context"
	"errors"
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
const Name = "Install packages into ext"

// Options holds the install flags.
type Options struct {
	Sum string
	Ext string
	Out io.Writer
}

// NewCommand wires phpscript install.
func NewCommand(_ *config.Config, _ *flags.Options) *cli.Command {
	opts := Options{Sum: "phpscript.sum", Ext: "ext", Out: os.Stdout}
	return &cli.Command{
		Name:  "install",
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

// Run installs each reference, then rewrites the sum and autoload files.
func Run(ctx context.Context, opts Options, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: phpscript install <reference>...")
	}
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	sum, err := sumfile.Load(opts.Sum)
	if err != nil {
		return err
	}
	for _, arg := range args {
		pkg, err := vendor.Install(ctx, opts.Ext, arg)
		if err != nil {
			return fmt.Errorf("install %s: %w", arg, err)
		}
		sum.Add(pkg)
		fmt.Fprintf(out, "installed %s %s\n", pkg.Reference, pkg.VCSRef)
	}
	return writeOutputs(opts, sum, out)
}

func writeOutputs(opts Options, sum *sumfile.File, out io.Writer) error {
	if err := sum.Save(opts.Sum); err != nil {
		return err
	}
	classes, err := autoload.Scan(opts.Ext)
	if err != nil {
		return err
	}
	if err := autoload.Write(opts.Ext, classes); err != nil {
		return err
	}
	fmt.Fprintf(out, "wrote %s with %d classes\n", opts.Sum, len(classes))
	return nil
}
