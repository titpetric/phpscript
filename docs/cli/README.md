# phpscript CLI

Install the command with Go:

```bash
go install github.com/titpetric/phpscript@latest
```

The binary is `phpscript`. Running a PHP file is the default command and these commands are interchangeable:

```bash
phpscript script.php
phpscript run script.php
```

You can use `titpetric/phpscript:latest` docker image (linux/amd64).

Use `phpscript -f config.yml ...` to load runtime and server settings from a YAML file. Without `-f`, the binary uses its embedded defaults. See [Configuration](../configuration.md) for every available setting.

`phpscript --help` prints the whole document: the commands, the global flags, each command's flags, plus a table of worked examples per command. On a terminal the command draws the tables. Redirected, the same document comes out as markdown.

## Global flags

Every command accepts these. A command reads the flags it needs. Write them before the command name or after: `phpscript --cover server` and `phpscript server --cover` are the same run.

| Flag              | What it does                                                                                                                                                          |
|-------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `-f`, `--file`    | Read a configuration file over the built-in defaults.                                                                                                                 |
| `-w`, `--workdir` | Change to this directory first and every relative path resolves below it. The command reads the configuration file from there too.                                    |
| `--include`       | Include a PHP file ahead of every entrypoint, when it exists. Also the `runner.include` configuration key.                                                            |
| `-v`, `--verbose` | Report more. What that means is the command's: fixture failures, bound names, a coverage percentage.                                                                  |
| `--cpuprofile`    | Write a pprof CPU profile of the command.                                                                                                                             |
| `--memprofile`    | Write a pprof heap profile when the command ends.                                                                                                                     |
| `--cover`         | Measure statement coverage. `line` writes the profile, `func` and `file` also print a report.                                                                         |
| `--coverfile`     | Where the profile goes. Implies `--cover`; `{time}` expands to a UTC timestamp and the command creates missing directories.                                           |
| `--covermode`     | What the profile records: `count` counts executions with an atomic increment, `atomic` marks a line once with a compare-and-swap. Implies `--cover`; default `count`. |
| `--stdlib`        | Install only these binding areas: `all`, `secure`, `exec`, comma separated. Default `all`.                                                                            |

`--stdlib` limits the standard library for the whole process. `secure` confines every binding to the runtime's sandbox. `exec` names `stdlib/pexec`, which runs a command with the permissions of the user running phpscript, outside every filesystem boundary. A name the flag leaves out stays undefined and nothing refuses it. A script calling it gets "call to undefined function" through every route: a direct call, a variable function, `call_user_func`, a callable, either engine.

```sh
# A server for untrusted sites: no exec, system, passthru, shell_exec or the shell quoting pair.
phpscript --stdlib=secure server
```

`--stdlib` takes a single value for the process, with no per-virtual-host form. An operator decides the reach of the runtime they started: a grant written per site would be a capability in the file a site's neighbours share. An unknown area name is an error, because falling back to `all` would read as a narrowed runtime and serve an unnarrowed one.

`--include` makes a single setting cover every way phpscript runs a tree: the server includes it ahead of each request's entrypoint, `run` ahead of the script, `test` ahead of each fixture and `lint` ahead of the checks and the names a linter knows are the names a request will find. A composer autoloader is the usual file:

## Instead of a command

These two run alone and exit. They are not flags a command accepts and the binary reads them before a command name. After one they belong to that command, and `phpscript test -t 10s` is still the test command's `--time`.

| Flag                 | What it does                                                                                                     |
|----------------------|------------------------------------------------------------------------------------------------------------------|
| `-t`, `--testconfig` | Report whatever would stop a server from starting under this configuration, and exit non-zero when there is any. |
| `-s`, `--signal`     | Send a signal to the server named by `server.pid_file`. The only verb is `reload`.                               |

```bash
phpscript -t                       # the built-in defaults, against ./public
phpscript -f config.yml -t         # a file, virtual hosts and all
phpscript -t ./site                # an application root, as `server` takes one
phpscript -f config.yml -s reload  # re-read the file without dropping connections
```

`-t` binds no socket, runs no `@startup` job, opens no connection and creates no trace storage: a configuration test leaves nothing behind. See [`phpscript server`](server.md#testing-a-configuration).

```bash
phpscript --include vendor/autoload.php server
phpscript --include vendor/autoload.php lint ./...
```

A tree that always wants it sets `runner.include` in its configuration instead. A virtual host sets the value in the `runner` block of its `phpscript.yml`, because each site has a separate vendor directory, while `--include` is the operator's setting for a tenant that named none.

## Commands

One page per command. `phpscript --help` prints the same set in a single document, with a table of worked examples per command.

| Command                                          | What it does                                                                          |
|--------------------------------------------------|---------------------------------------------------------------------------------------|
| [`phpscript run <file.php>`](run.md)             | Parse and execute a PHP script in CLI mode. The default command.                      |
| [`phpscript server [directory]`](server.md)      | Serve one application root, or the virtual hosts the configuration lists.             |
| [`phpscript test <path>...`](test.md)            | Run the `.phpt` fixtures below a path, on one runtime or on every runtime.            |
| [`phpscript install <reference>...`](install.md) | Fetch the newest release of each reference into `ext/`, with a sum and an autoloader. |
| [`phpscript use code <path>`](use.md)            | Record a local code root the class map scans beside `ext/`.                           |
| [`phpscript update [reference...]`](update.md)   | Re-check the installed packages and vendor any newer release.                         |
| [`phpscript lint <path>...`](lint.md)            | Report undefined names, unreachable code and flatstack compatibility.                 |
| [`phpscript fmt <path>...`](fmt.md)              | Rewrite PHP files in the canonical form, or name the ones that would change.          |
| [`phpscript list <path>...`](list.md)            | A markdown inventory of the routes, files and classes of a tree.                      |
| [`phpscript info [path...]`](info.md)            | The runtime environment, and everything this build binds.                             |
| [`phpscript ast <file.php>`](ast.md)             | The token stream a file parses to.                                                    |
| [`phpscript version`](version.md)                | Build and module information.                                                         |

## External tools

Like `git-st` runs as `git st`, an executable named `<binary>-<tool>` on `PATH` runs as `<binary> <tool>`. Install `phpscript-gen` on `PATH`:

- `phpscript gen args...` runs it with `args...`, whole and unparsed: its flags belong to the tool.
- `phpscript --help` lists `gen` among the commands, with the first line of its `--help` as the title, and prints its full `--help` with the `phpscript gen` heading, with every `phpscript-gen` in that text rewritten to `phpscript gen`.
- A tool named like a built-in replaces that command. A coverage-built `phpx-test` on `PATH` handles `phpx test`.

The prefix comes from the base name of the running binary (`os.Args[0]`): no fixed string. `phpscript` loads `phpscript-*` alone. A copy renamed `phpx` loads `phpx-*` alone. Neither sees the other's tools. A name matches when a `-` follows the prefix: `phpxy-gen` belongs to neither. Within one prefix the first directory on `PATH` holding a name wins. The tool must come first on the command line: `phpscript gen -v`, not `phpscript -v gen`.

A tool binary can be a copy of the program itself. When `argv[0]` has the form `<binary>-<tool>`, the tool part is the command: `phpx-test --matrix x` runs as `phpx-test test --matrix x`. A coverage build of phpx answers as `phpx test`. A release file name such as `phpscript-linux-amd64` is not a tool name and discovery skips the name. A binary built with `go build -cover`, started without `GOCOVERDIR`, sets it to `cover/<binary>` and starts itself again: the coverage runtime reads the variable before any code runs. See [how to collect Go code coverage](../guides/how-to-collect-go-code-coverage-from-phpscript-phpx-test.md).

Discovery reads `PATH` once per process and memoizes it, along with each tool's `--help`. The code is `toolchain`.

## Docker image

Build a local binary and image from source:

```bash
CGO_ENABLED=0 go build -o bin/ .
docker build -t titpetric/phpscript:latest -f docker/Dockerfile .
```

The test database services live in the integration suite of the [phpscript-tests](https://github.com/titpetric/phpscript-tests) repository.

## Embedding from Go

The CLI is a thin wrapper around the Go runtime. For applications that need host bindings, construct a `runner.Runtime` directly and register functions, constructors, or request context values from Go code.

```go
rt, err := runner.New(os.Stdout, runner.Options{RootFS: os.DirFS(".")})
if err != nil {
	log.Fatal(err)
}
rt.RegisterConstructor("Storage", NewStorage)
```

This enables PHP code such as `new Storage` to use Go-backed values. Constructor and method parameters receive `context.Context` automatically when the Go function signature declares it. Such an error becomes a PHP runtime exception.
