# phpscript - A custom PHP-flavoured runtime written in Go

This is a PHP interpreter written in Go, with a bytecode backend and an HTTP server built in. It runs a subset of the language and of the standard library. `phpscript list --bindings` prints the bindings this build holds, and `phpscript info` counts those bindings. The parts it does not run are decisions as often as gaps: see [Design decisions](./docs/design.md) for the rejected features and [the language reference](./docs/reference/README.md) for the unimplemented ones.

## One API, six runtimes

One set of endpoints written six ways, each in a directory under `testdata/`, all driven by one load generator. `GET /hello` at concurrency 1, four workers a side, four cores, six segments of 3s, measured on `2f756154` by `scripts/benchmark.php`:

| Runtime                                                                                                                | `/hello`               | p90 us | p99 us |
|------------------------------------------------------------------------------------------------------------------------|------------------------|--------|--------|
| [`goserver`](./testdata/goserver/README.md), net/http and no VM, the floor                                             | 26006 req/s, 35 us/req | 44     | 141    |
| [`phpscript-http-bridge`](./testdata/phpscript-http-bridge/README.md), a PHP program that is the server                | 21595 req/s, 42 us/req | 52     | 192    |
| [`phpscript-go-runtime-server`](./testdata/phpscript-go-runtime-server/README.md), the same server under `runtime: go` | 21734 req/s, 42 us/req | 52     | 173    |
| [`phpscript-service`](./testdata/phpscript-service/README.md), `@route` endpoints under `phpscript server`             | 12081 req/s, 73 us/req | 99     | 402    |
| [`php-vanilla`](./testdata/php-vanilla/README.md), Slim on nginx with php-fpm                                          | 2429 req/s, 383 us/req | 496    | 900    |
| [`php-vanilla`](./testdata/php-vanilla/README.md), Slim on apache with mod_php                                         | 2128 req/s, 446 us/req | 514    | 860    |

Each directory's README explains the numbers and the per-request cost of the stack. `phpscript-http-bridge`, `phpscript-go-runtime-server` and `phpscript-service` answer under each execution model: Path B twice, the second with `runner.runtime: go`, then Path A. This one goes stale the moment either path changes. It names the commit it describes, and these commands write it again:

```sh
BENCH_TARGETS="goserver bridge goruntime service vanilla-apache vanilla-nginx" scripts/bench-http.sh after
scripts/benchmark.php
```

- [About phpscript](./docs/README.md)
- [Design decisions](./docs/design.md)
- [Language reference and PHP compatibility](./docs/reference/README.md)
- [Installation and CLI reference](./docs/cli/README.md)
- [Configuration](./docs/configuration.md)
- [Security](./docs/security.md)
- [Testing and extending tests](./docs/testing.md)
- [Test fixture results](https://github.com/titpetric/phpscript/releases/latest/download/test-fixtures.md)
- [Code coverage](https://github.com/titpetric/phpscript/releases/latest/download/phpscript.md)
- [Naming conventions](./docs/naming-conventions.md)
- [Adding a binding, start to finish](./docs/bindings-regexp.md)
- [Glossary](./docs/GLOSSARY.md)
- [Go Reference](https://pkg.go.dev/github.com/titpetric/phpscript)
- [Building an application](./docs/use-cases/application.md)
- [Use cases](./docs/use-cases)

## Current state

`.phpt` fixtures settle behaviour: each starts by running the source through real `php`, and `phpscript test --matrix --skip-php=false ./tests/...` checks runtime output against `php` output on both engines and on `php` itself. The [test fixture results](https://github.com/titpetric/phpscript/releases/latest/download/test-fixtures.md) come out of that run and hold every fixture, its area and its columns. A table copied into this page goes stale the moment an area grows, as this one did.

The coverage suite in `phpscript-tests` collects the Go test profile and the phpscript fixture profile and combines them into splint's document of the tree, rendering the [code coverage](https://github.com/titpetric/phpscript/releases/latest/download/phpscript.md) report per package, with [the detail](https://github.com/titpetric/phpscript/releases/latest/download/phpscript-detail.md) per function. Each row lists the cognitive complexity and the line count next to the percentage. A low number says whether there is a branch left to cover or nothing to cover at all.

Those documents change on every run. `.gitignore` holds them. The test suites write them under their `dist/` directory, and `atkins publish` attaches them to the release, where the links above resolve.

## Building a docker image

You can build a docker image from source as follows:

```
CGO_ENABLED=0 go build -o bin/ .
docker build -t titpetric/phpscript:latest -f docker/Dockerfile .
```

The testing and benchmarking suites live in the [phpscript-tests](https://github.com/titpetric/phpscript-tests) repository.

## Contributing

Contributions welcome. Open an issue to discuss before opening PRs.
