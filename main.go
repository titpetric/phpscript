package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	_ "embed"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	_ "modernc.org/sqlite"

	"github.com/titpetric/cli"

	"github.com/titpetric/phpscript/cmd/phpscript/ast"
	fmtcmd "github.com/titpetric/phpscript/cmd/phpscript/fmt"
	"github.com/titpetric/phpscript/cmd/phpscript/helpdocs"
	"github.com/titpetric/phpscript/cmd/phpscript/info"
	"github.com/titpetric/phpscript/cmd/phpscript/lint"
	"github.com/titpetric/phpscript/cmd/phpscript/list"
	"github.com/titpetric/phpscript/cmd/phpscript/run"
	"github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/cmd/phpscript/version"
	"github.com/titpetric/phpscript/config"
	"github.com/titpetric/phpscript/internal/flags"
	"github.com/titpetric/phpscript/internal/table"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner"
	database "github.com/titpetric/phpscript/stdlib/ps"
	"github.com/titpetric/phpscript/toolchain"
	"github.com/titpetric/phpscript/toolchain/installcmd"
	"github.com/titpetric/phpscript/toolchain/testcmd"
	"github.com/titpetric/phpscript/toolchain/updatecmd"
	"github.com/titpetric/phpscript/toolchain/usecmd"
)

func main() {
	// A <binary>-<tool> name holds its command, and a coverage build needs
	// GOCOVERDIR before the process starts. Both resolve up front.
	os.Args = toolchain.CommandArgs(os.Args)
	toolchain.CoverRelaunch()
	// An external <binary>-<tool> on PATH takes the line before anything else
	// parses it, which leaves its flags to it.
	if code, ok := runTool(os.Args, os.Getenv("PATH")); ok {
		os.Exit(code)
	}
	err := start()
	// A script's exit() ends the process with its code after the command's
	// deferred work ran: the command stops the CPU profile and writes the heap
	// profile, and neither happens behind an os.Exit inside the run.
	if exitErr, ok := runner.IsExit(err); ok {
		os.Exit(exitErr.Code)
	}
	switch {
	case err == nil:
	case errors.Is(err, server.ErrReported):
		// Already reported. A configuration that fails its own test is an
		// outcome the caller named, and no unexpected error.
		os.Exit(1)
	default:
		log.Fatalf("Unexpected error: %v", err)
	}
}

func start() error {
	// -f and -w decide what every command takes and this reads both before it
	// builds one: -w moves the process, and the read of the configuration file
	// starts from where it lands.
	//
	// What follows the script is the script's own. This sets it aside first
	// and no -f or run flag comes out of it.
	head, scriptArgs := flags.Split(os.Args[1:], isCommand)
	globals, args, err := flags.Pre(head)
	if err != nil {
		return err
	}
	if err := globals.Chdir(); err != nil {
		return err
	}
	// -t reads the file itself: a configuration that does not load is one
	// of the things it reports.
	if globals.TestConfig {
		return testConfig(globals, args)
	}

	appConfig, err := loadConfig(globals.ConfigFile)
	if err != nil {
		return err
	}
	globals.FromConfig(appConfig)

	if globals.Signal != "" {
		return server.Signal(appConfig, globals.Signal, os.Stderr)
	}

	// The process environment comes first so `phpscript run` keeps the
	// connections it had, with the env block and the database block of
	// `config/config.yml` on top.
	env := append(append([]string{}, os.Environ()...), appConfig.Env...)
	database.Default = database.NewConnections(env, appConfig.Database)

	if os.Getenv("DEBUG") != "" {
		log.Println("sql_drivers", sql.Drivers())

		if val, ok := database.Default.(model.ExtendedDatabaseProvider); ok {
			connectionList := val.List()
			log.Println("connections", len(connectionList))
			for k, v := range connectionList {
				log.Println(k, v)
			}
		}
	}

	version.Build = version.Info{
		Version:    Version,
		Commit:     Commit,
		CommitTime: CommitTime,
		Branch:     Branch,
	}

	binary := toolchain.Binary(os.Args[0])
	tools := toolchain.Discover(binary, os.Getenv("PATH"))
	commands := withTools(commands(), binary, tools)

	app := cli.NewApp("phpscript")
	for _, command := range commands {
		app.AddCommand(command.name, command.title, decorate(&appConfig, globals, command))
	}
	app.DefaultCommand = "run"

	// The library's own help is the command list alone. This answers a request
	// for the whole document before the library picks a command; `phpscript
	// <command> --help` still resolves through the library, which prints the
	// command's flags and the Usage text decorate attached.
	if wantsHelp(args) {
		if err := writeHelp(os.Stdout, commands); err != nil {
			return err
		}
		writeToolHelp(os.Stdout, binary, tools)
		return nil
	}
	args = flags.Hoist(args, app.HasCommand)
	if len(scriptArgs) > 0 {
		args = append(append(args, "--"), scriptArgs...)
	}
	return app.RunWithArgs(args)
}

// testConfig is phpscript -t, args holding an application root when named.
func testConfig(globals *flags.Options, args []string) error {
	var root string
	if len(args) > 0 {
		root = args[0]
	}
	return server.Check(globals.ConfigFile, root, os.Stdout, os.Stderr)
}

// commands is the set of commands this binary holds. Every constructor takes
// the configuration plus the global options; the table names both. No
// closure per command closes over the values it needs. A function or a
// test can bind the same table the binary runs.
func commands() []registration {
	return []registration{
		{"ast", ast.Name, ast.NewCommand},
		{"fmt", fmtcmd.Name, fmtcmd.NewCommand},
		{"info", info.Name, info.NewCommand},
		{"install", installcmd.Name, installcmd.NewCommand},
		{"lint", lint.Name, lint.NewCommand},
		{"list", list.Name, list.NewCommand},
		{"run", run.Name, run.NewCommand},
		{"server", server.Name, server.NewCommand},
		{"test", testcmd.Name, testcmd.NewCommand},
		{"update", updatecmd.Name, updatecmd.NewCommand},
		{"use", usecmd.Name, usecmd.NewCommand},
		{"version", version.Name, version.NewCommand},
	}
}

// registration records one command as main does: its name, its action, and
// how to build it, feeding a list the help document reads;
// cli.App holds the same entries and publishes none of them.
type registration struct {
	name  string
	title string
	new   func(*config.Config, *flags.Options) *cli.Command
}

// isCommand reports whether name is a phpscript command.
func isCommand(name string) bool {
	for _, command := range commands() {
		if command.name == name {
			return true
		}
	}
	return false
}

// decorate binds the shared flags onto a command and wraps its Run with the
// work they imply. No command package repeats either. It also attaches the
// command's examples, which `phpscript <command> --help` prints beneath
// the usage line.
func decorate(appConfig *config.Config, globals *flags.Options, command registration) func() *cli.Command {
	return func() *cli.Command {
		c := command.new(appConfig, globals)
		c.Bind = globals.BindWith(c.Bind)
		c.Run = globals.RunWith(c.Run)
		if c.Usage == nil {
			c.Usage = func() string {
				return helpdocs.Examples(command.name, !table.IsTerminal(os.Stdout))
			}
		}
		return c
	}
}

// wantsHelp reports whether the arguments name help ahead of a command. A help
// flag after a command name belongs to that command, which the library
// answers.
func wantsHelp(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			return true
		case "help":
			return true
		default:
			if len(arg) > 0 && arg[0] != '-' {
				return false
			}
		}
	}
	return false
}

// writeHelp renders the long help: the shared flags once, then every command
// with the flags it adds and its examples.
func writeHelp(f *os.File, commands []registration) error {
	markdown := !table.IsTerminal(f)

	shared := helpdocs.NewFlagSet("phpscript")
	(&flags.Options{}).Bind(shared)

	entries := make([]helpdocs.Command, 0, len(commands))
	for _, command := range commands {
		// This builds and binds the command with a throwaway set holding
		// both, then drops the shared names: the rest is what the command
		// adds, the one part worth repeating per section.
		// No configuration and no typed flags: the help lists what a command
		// takes, the same set whatever this run targets.
		both := helpdocs.NewFlagSet(command.name)
		if bind := command.new(nil, &flags.Options{}).Bind; bind != nil {
			bind(both)
		}
		own := helpdocs.NewFlagSet(command.name)
		both.VisitAll(func(flag *helpdocs.Flag) {
			if shared.Lookup(flag.Name) == nil {
				own.AddFlag(flag)
			}
		})
		entries = append(entries, helpdocs.Command{Name: command.name, Title: command.title, Flags: own})
	}
	return helpdocs.Write(f, "phpscript", shared, entries, markdown)
}

// runTool execs the tool named by argv[1] when <binary>-<tool> is on path, and
// reports its exit code. A tool named like a built-in replaces the built-in.
func runTool(argv []string, path string) (int, bool) {
	if len(argv) < 2 {
		return 0, false
	}
	tools := toolchain.Discover(toolchain.Binary(argv[0]), path)
	tool, ok := toolchain.Find(tools, argv[1])
	if !ok {
		return 0, false
	}
	return toolchain.Exec(tool, argv[2:]), true
}

// withTools lists the discovered tools among the commands. A tool replaces the
// built-in of its name and withTools appends the rest.
func withTools(base []registration, binary string, tools []toolchain.Tool) []registration {
	out := append([]registration{}, base...)
	for _, tool := range tools {
		entry := registration{tool.Name, toolchain.Title(binary, tool, tools), func(*config.Config, *flags.Options) *cli.Command {
			return &cli.Command{
				Name:  tool.Name,
				Title: toolchain.Title(binary, tool, tools),
				Run: func(_ context.Context, args []string) error {
					os.Exit(toolchain.Exec(tool, args))
					return nil
				},
				Usage: func() string { return toolchain.Help(binary, tool, tools) },
			}
		}}
		replaced := false
		for i := range out {
			if out[i].name == tool.Name {
				out[i], replaced = entry, true
			}
		}
		if !replaced {
			out = append(out, entry)
		}
	}
	return out
}

// writeToolHelp prints the sanitized --help of each discovered tool.
func writeToolHelp(f *os.File, binary string, tools []toolchain.Tool) {
	for _, tool := range tools {
		fmt.Fprintf(f, "\n## %s %s\n\n%s\n", binary, tool.Name, toolchain.Help(binary, tool, tools))
	}
}
