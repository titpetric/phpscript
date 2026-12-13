# Testing

`docs/testing.md` is the reference: fixtures, the pairing rules and the suite configuration. This page groups the commands and the runtime-server checks.

## Go tests

```sh
go install .
go test ./...
```

A source file keeps its test in a file named for the source. A behaviour table, a benchmark arrangement and an issue regression go under `tests/`. Run the package tests for an area before the tree, then the tree.

## Fixtures

A language or runtime change lands with a `.phpt` fixture in the matching `tests/fixtures/<area>` folder, or with a `<name>_test.php` body and its `<name>_test.txt` output. Start resolution at the fixture folder and copy shared support files into it.

```sh
phpscript test ./...
phpscript test --matrix --skip-php=false tests/fixtures/stdlib/go/...
```

`./...` runs a tree. `phpscript test .` matches only fixtures directly in the directory. A fixture naming PHP behaviour passes only when its php column passes.

## Runtime servers

The go runtime binds `net/http` as the package declares: `http.NewServeMux`, `$mux->handle($pattern, $callable)`, `http.ListenAndServe($addr, $mux)`. A PHP closure passed where Go requires an `http.Handler` becomes an `http.HandlerFunc` that runs on a worker fork. `new http.ServeMux` and `new http.Server` remain the struct constructors the package declares.

The flat bytecode compiler refuses a program that imports `net/http` and registers a handler. `flatstack.Supports` answers false, and embedding runs the whole program on the runner VM, which owns the callable-to-handler conversion. The bytecode closure is a Go function value a worker fork cannot run.

The handler pool is one per runtime, half the logical CPU count and never below 2. `net/http` starts a goroutine per request. The pool is the boundary where those goroutines enter PHP. A request finding every worker busy waits in the queue.

A Go host binds a PHP function to its own router with the `phpscript` package:

```go
mux := http.NewServeMux()
if err := phpscript.Bind(mux, rt, "GET /greet", "App\\index"); err != nil {
	log.Fatal(err)
}
```

Run the servers:

```sh
TESTSERVER_ADDR=127.0.0.1:8099 phpscript -f testdata/phpscript-go-runtime-server/phpscript.yml \
    run testdata/phpscript-go-runtime-server/server.php
```

Check every route with `curl`, then check that Ctrl-C and SIGTERM end the process. `SIGHUP` does not reload the bare server.

## Concurrency benchmarks

`scripts/bench-http.sh` sweeps `-c1` and `-c2` by default. `-c` is the number of open connections, not goroutines. The server answers on its worker count, which defaults to half the cores. Both sides run at the same worker count behind the same queue of 64.

```sh
BENCH_TARGETS="goserver bridge goruntime" scripts/bench-http.sh after
```

A concurrency crash names a shared-runtime fault. Queue depth cannot cause one. Each handler runs on a fork. Two requests never share frames, output, statics or request state.

## Gates

```sh
splint ./...
ruleslint
./scripts/vale-gate.sh
atkins lint
```

`atkins` runs the default pipeline, including the generated files. Never hand-edit a generated doc.
