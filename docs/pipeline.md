# The pipeline

`atkins` runs the jobs of [`atkins.yml`](../atkins.yml). A job's name and `desc` state its purpose. This document holds the reasoning behind the order, the splits and the generation. `atkins.yml` writes one comment above each top-level key. A nested key, a list item, a value take none.

`atkins --final default` is the gate. It reads a change: the Go suite, the formatter, the generated pages and the image. The file sets `GOFLAGS: ""` at the top: a `-mod=mod` inherited from a go.work environment breaks every go command.

## What the default pipeline runs

| Order | Job                  | What it settles                                  |
|-------|----------------------|--------------------------------------------------|
| 1     | `go vet ./...`       | the source, ahead of the suite                   |
| 2     | the Go suite         | every package, compiled once                     |
| 3     | `go install .`       | the binary the generated pages read              |
| 4     | `test:introspection` | the three generated reference pages, regenerated |
| 5     | `fmt`                | the source and the markdown, generated pages too |
| 6     | `bake`               | the image for both architectures, into the cache |

`test:detail` runs the same suite under `-cover -coverpkg=./...`, which instruments every package and writes `cover/pkg.cov`. Instrumenting the whole module costs a second full compile. The gate runs the plain suite and pays for the profile on demand. `atkins test:detail` precedes `atkins cover` and `atkins gen`.

`fmt` runs once, after generation, over the source and the pages together. Every formatting job calls `fmt`, never `splint fix` alone. The two passes cannot drift apart.

`go install .` precedes `test:introspection`, which runs `phpscript info` against a binary that matches the tree because the released one may predate the change. It leaves nothing behind but the binary.

`lint` is a separate job. It runs over the source `fmt` has settled, ahead of the test legs: a prose finding costs seconds to fix, the suite costs minutes to reach.

## What ci:daily runs

`ci:daily` runs the suites a push cannot: `sca:vuln` first, then `deploy` to publish the image, then `test:detail` for the coverage profile, `db:up`, `test:phpscript:run`, `test:phpscript:matrix` and `test:lifecycle`. The pipeline declares the name a scheduler looks for, while the schedule itself lives outside the repository. The default gate never starts a docker service, a second runtime or a server process.

`bake` owns the image. It builds `docker/Dockerfile.build` for `linux/amd64` and `linux/arm64`, tagged `titpetric/phpscript:latest`, a tag that follows `main` and is unstable. `atkins deploy` publishes it. A release sets `TAG` before that push. `ci:daily` publishes it before the integration legs.

The first run creates the `docker-container` builder `phpscript`, because the default driver pushes a single platform. `bake` runs one `docker buildx bake` that builds both platforms into the builder's cache, and `atkins deploy` pushes `latest-amd64` and `latest-arm64` as separate images. A source change reuses the Go module and compile caches through the mounts in the Dockerfile.

`mysql` and `postgres` are test infrastructure. `test-database.php` and the `platform_database` fixtures query all three dialects, and sqlite alone would miss a dialect divergence. `compose.yml` includes both service files, and `ci:daily` starts them with `db:up` and tears them down when the run ends.

## The jobs outside the default pipeline

`setup` installs the tools `atkins.yml` calls by name, `splint` and `ruleslint`, at the revision their repository holds. The repository changes them. A tag would lag a fix made for a job here.

`bench` delegates to two jobs. `taskset -c 3` narrows the affinity mask to one core. Go reads that mask for `GOMAXPROCS`, leaving a `b.RunParallel` benchmark there to run a single goroutine: a contention fix measures as zero, a contention regression as nothing. `bench:pinned` skips three parallel benchmarks. `bench:parallel` runs them unpinned, at the higher `-count`: a parallel benchmark on a shared box is the noisiest number in the set. `BenchmarkLookupTreeSize` is serial, and the `$` anchoring the first selector name keeps it in the pinned job.

Both halves nest their variables in `env.vars`. A flat `env` block reaches the command line, not the child process: `$PARALLEL` expands to nothing, the pinned job skips nothing and runs three parallel benchmarks as a single goroutine, the parallel job matches nothing and runs none, and `GOMEMLIMIT`, `GOGC`, `CGO_ENABLED` never reach `go test`.

A bench sweep costs minutes of pinned CPU and answers a performance question, which keeps it out of `default`. Durable numbers land as curated tables in [Allocation and performance](allocation-performance.md), and the `bench*.txt` files are in `.gitignore`.

`publish` shadows the `publish` alias the release skill contributes. `atkins publish` attaches everything a release holds, the binaries included. `release:publish` keeps its name. Run `atkins bake` and `atkins gen` first: the release skill creates a release for an existing tag and never creates the tag. `bin/` plus three generated documents are in `.gitignore` for the same reason.

The shared release skill builds through docker and names one tag. `release:notes` and `release:binaries` read git instead: every tag without a release, built from its source with `go build` alone. `scripts/release.sh --help` states the flags.

## The supply chain

`sca:vuln` runs `govulncheck` over the module and fails on a vulnerability the binary reaches. `ci:daily` runs it ahead of `deploy`. A nightly image then does not publish a reachable advisory. The command names the tool version. The job runs it with `go run`, which leaves the module's own requirements alone.

An SBOM describes one artifact. This repository publishes two, a static binary and a container image, and each takes its document from the build that produced it.

`scripts/release.sh` writes a CycloneDX document beside every binary it builds. The document reads the build metadata inside the binary. It names the modules the linker kept and the Go version that built it. A module the source tree never links stays out. A release holds one document per binary, `<name>-<goos>-<goarch>.cdx.json`. The tag supplies the version that license detection reads.

The image takes its document from BuildKit. Both targets in `docker-bake.hcl` declare `attest = ["type=sbom"]`, which makes `atkins deploy` attach an SPDX document to the manifest it pushes. The registry keeps the document alongside the image. A pull by digest brings both:

```sh
docker buildx imagetools inspect titpetric/phpscript:latest-amd64 \
  --format '{{json .SBOM}}'
```

The image document covers the Alpine packages and the binary, and the release document covers the binary alone. A consumer that pulls the image reads the attestation. A consumer that downloads the binary reads the release asset.

## Generation

Three generated files are in git. `test:introspection` rewrites them in the default pipeline. Hand-written reference pages link them, and `docs/reference/README.yml` registers them.

| File                                            | Written by                |
|-------------------------------------------------|---------------------------|
| `docs/reference/README.md`                      | `php README.php`          |
| `docs/reference/extensions/implemented-apis.md` | `scripts/list-apis`       |
| `docs/reference/extensions/go-imports.md`       | `scripts/docs-go-imports` |

The two listings read the runtime the build binds. `scripts/docs-go-imports` renders the rows `phpscript list --runtime=go --bindings --json` prints, with the prose around them in `go-imports.md.tpl`, near the page.

The index comes first, the markdown second. The index is a Go file the next build embeds: a shipped binary holds no source tree, and `phpscript list --classes` answers out of the index. `scripts/list-apis --index` writes that file and takes no redirection, which would truncate the bytes the compiler is about to embed. The job ends with `splint fix --markdown ./...`. Each generator emits an unpadded table, and the formatter repads it, leaving a generated file dirty after every run.

`.gitignore` names three more. They travel as release assets: each changes on every run, and generating them inside a correctness run dirtied the tree on every invocation.

| File                                | Written by            | Reads                                 |
|-------------------------------------|-----------------------|---------------------------------------|
| `docs/test-fixtures.md`             | `atkins gen:fixtures` | a matrix run of the suite             |
| `docs/coverage/phpscript.md`        | `atkins cover`        | `cover/pkg.cov`, `cover/fixtures.cov` |
| `docs/coverage/phpscript-detail.md` | `atkins cover`        | `cover/pkg.cov`, `cover/fixtures.cov` |

`atkins gen` writes each, `atkins release:docs` attaches them, and `atkins publish` runs both halves. Do not commit one.

`gen:fixtures` is the matrix run again with `-o`, a second execution of the suite. The gate runs on every pipeline invocation and this job does not. Paying for the report on demand is the cheaper half. The command names no `--profile`, `--count` or `--time`: a timing that differs by a millisecond per run would dirty every commit.

`test:phpscript:cover` builds the binary with `-cover` and runs the fixtures with `GOCOVERDIR` set. The Go code a fixture reaches lands in `cover/fixtures.cov`. `test:detail` covers the suite. The fixtures cover the bindings and runtime code a script drives.

The Go coverage pair reads the `cover/pkg.cov` that `test:detail` wrote and, when present, the `cover/fixtures.cov` that `test:phpscript:cover` wrote, through the `.md.tpl` template beside each document. Merging both profiles keeps fixture-driven bindings visible in the package report. `splint coverage` answers this. splint reads the Go source alongside the profile, which lets a row hold the cognitive complexity and the line count next to the percentage, sorted, in markdown tables. Two documents: a reader scans the per-package summary, while the per-function detail serves somebody hunting the gap. Each is the same command with the other template.

A tree without a measurement leaves the documents alone and writes no empty report. The coverage pair needs `atkins test:detail`. It names the missing input and exits 0.

`atkins gen` ends with `fmt`. The coverage tables come out of splint with padding the markdown pass rewrites, and without that pass the target always leaves a diff. `atkins cover` alone runs no `fmt`. Run it by hand and leave the padding alone.

Each release asset keeps its basename. `docs/coverage/phpscript.md` links `phpscript-detail.md` by a bare filename, and gh serves a tag's assets from one flat directory. The link resolves between two assets by the names this table records. The part after `#` in an `assets` entry is gh's display label, which keeps the list readable, and renames nothing.

## The linters

`splint ./...` runs bare, over all rules at all severities: one finding fails the run. It had a ratchet over `scripts/splint-baseline.json` until the tree reached zero. A baseline records the findings of the commit that writes it: eighteen files over the length limit stayed there while nobody lowered the number, and the count drifted above the recorded number without failing anything. The target for each rule is zero.

vale keeps its gate: its exit status reads a rule's level alone. Three write-good rules at `level: warning` printed 4,606 findings and passed. [`scripts/vale-gate.sh`](../scripts/vale-gate.sh) states the reasoning. Its baseline holds no rule at all.

`ruleslint` reads `.ruleslint.conf`: every file under `stdlib/go/bindings` binds one import path from `init()`, with the names inside the installer closure `runner.RegisterNamespace` takes. A file declares no package-level `const`, `var` or `type`: the init body spells the area and nothing outlives the call. The principle is the tree's: the tree avoids package state, and a table belongs to the function that reads it.

`docpaths-gate` fails a document that names a source file in an inline code span or a relative link. Files move and packages reorganize, and no prose linter reads the tree. A document links the generated reference instead. [`scripts/docpaths-gate.sh`](../scripts/docpaths-gate.sh) holds the rule.

`bindlint` is the house rule splint cannot see. A binding that points at `*model.Array` or `*model.Object` answers for the values the interpreter built and refuses the Go slice, map or struct another binding returned. [Allocation and performance](allocation-performance.md) states the rules it reads.

`lint` runs over markdown the formatter has already settled. A finding there is prose, not padding.

## Fixture paths

`phpscript test ./...` runs a tree. `phpscript test .` matches only the fixtures directly in the directory and can silently pass. Every job spells the `./...`: a job that omits it points at a directory of folders and passes over nothing.

`test:phpscript:matrix` runs every fixture on all three runtimes. A divergence between the two Go runtimes, or between phpscript and php itself, fails the pipeline. The job reports the suite and writes no file.

`test:lifecycle` drives the server like an operator: a real process, a real pidfile, a real signal. No fixture reaches any of that. Two parts matter most: the pidfile names the running process, and a refused reload leaves it serving. A Go test in the same process cannot reach either.

## The inlined commands

The pipeline names its commands directly. A job changes here and nowhere else. Every `.cov` file this tree produces goes under `cover/`, which puts the coverage artifact of a run in one directory.

`test:detail` puts the package list last. gotestsum passes everything after `--` to go test, and `-coverprofile` writes no profile, silently, when the list precedes the flags.

`splint fix ./...` runs one pass over the source data model: every import block grouped and ordered, an import nothing reaches taken out, an import a name needs put in. `go mod tidy` follows it. `splint fix --markdown ./...` rewrites the documents and leaves the Go alone.

`lint` checks no formatting. The formatter settles a heading level, a list marker, a run of spaces, and takes no configuration. A check would report a file nobody had run the formatter over. vale runs from the repository root, where it finds `.vale.ini` and `.vale/styles`. The root also reaches the Go doc comments, which answer to the same prose rules as a document. `scripts/vale-gate.sh` runs where the repository holds one.
