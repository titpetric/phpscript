package testcmd

import (
	"context"

	"github.com/titpetric/cli"

	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/flags"
)

// NewCommand creates a new test command.
func NewCommand(cfg *config.Config, globals *flags.Options) *cli.Command {
	appConfig := config.Value(cfg)

	var opts Options
	var bound *cli.FlagSet
	return &cli.Command{
		Name:  "test",
		Title: Name,
		Bind: func(fs *cli.FlagSet) {
			// Kept so Run can read which flags the command line names. A
			// configuration supplies a default and a flag overrides it, and
			// the value alone cannot tell the two apart: an operator forcing
			// -p 1 over a file naming 4 means it.
			bound = fs
			fs.BoolVar(&opts.JSON, "json", false, "Write machine-readable JSON to stdout")
			fs.BoolVar(&opts.Matrix, "matrix", false, "Run every fixture through all runtimes and report a matrix")
			fs.BoolVar(&opts.SkipPHP, "skip-php", true, "With --matrix, leave the php binary out: the built-in runtimes alone. Pass --skip-php=false to run php")
			fs.IntVarP(&opts.Parallel, "parallel", "p", 1, "Run up to N fixtures concurrently")
			fs.IntVarP(&opts.Count, "count", "c", 0, "Run each test N times; with --time, produce N benchmark samples")
			fs.DurationVarP(&opts.Time, "time", "t", 0, "Run each test for this duration per benchmark sample (e.g. 10s)")
			fs.BoolVar(&opts.Profile, "profile", false, "Report memory usage per run (allocs/op, B/op)")
			fs.StringVarP(&opts.Output, "output", "o", "", "Write a Markdown report of the results to this file")
			fs.BoolVar(&opts.Split, "split", false, "With --cover, also write each fixture's own coverage next to it as <fixture>.cov")
			fs.StringVar(&opts.Cache, "cache", CacheWorker, "Scope of the parse caches: worker (one per worker loop, the default) or off (a new one per fixture run)")
		},
		Run: func(ctx context.Context, args []string) error {
			opts.Include = globals.Include
			opts.Verbose = globals.Verbose
			opts.Cover = globals.Cover
			opts.CoverFile = globals.CoverFile
			opts.CoverMode = globals.CoverMode
			opts.Config = appConfig
			opts.typed = func(name string) bool { return bound != nil && bound.Changed(name) }
			return Run(ctx, args, opts)
		},
	}
}
