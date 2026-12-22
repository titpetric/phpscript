# The pipeline

`atkins` runs the jobs of [`atkins.yml`](../atkins.yml). A job's name and `desc` state its purpose. This document holds the reasoning behind the order, the splits and the generation. `atkins.yml` writes one comment above each top-level key. A nested key, a list item, a value take none.

`atkins --final default` is the gate for basic development. It reads a change: the source, the formatter and the generated pages. The file sets `GOFLAGS: ""` at the top: a `-mod=mod` inherited from a go.work environment breaks every go command.

## What the default pipeline runs

| Order | Job                  | What it settles                                  |
|-------|----------------------|--------------------------------------------------|
| 1     | `lint`               | `go vet` and `ruleslint` over the source         |
| 2     | `fmt`                | the Go source and the markdown, tidied           |
| 3     | `install`            | the binary the generated pages read              |
| 4     | `test:introspection` | the generated reference pages, regenerated |

`go install .` precedes `test:introspection`, which runs `phpscript info` against a binary that matches the tree because the released one may predate the change. It leaves nothing behind but the binary.

`fmt` runs `go mod tidy` and `splint fix --markdown ./...`, over the source and the pages together. Every formatting job calls `fmt`, never `splint fix` alone. The two passes cannot drift apart. `gen` ends with `fmt` for the same reason.

`lint` is a separate job. It runs over the source `fmt` has settled: a prose finding costs seconds to fix, the suite costs minutes to reach.

## Test suites outside the repository

The test and benchmark suites live in `phpscript-tests`, one directory per suite. Each carries an `atkins.yml` with a default pipeline, clones the source to `src/` when missing, and writes its artifacts under `dist/`.

The `unit` suite runs `go test ./...`. The `integration` suite runs the tagged Go tests in `tests/integration`, the phpscript fixture matrix against the compose services, the database scripts and the server lifecycle. The `integration` build tag selects Go tests only; the phpscript fixtures run by path under `--matrix`.

The `coverage` suite runs the Go tests and a coverage-built `phpscript` through the fixture matrix, merges both coverage directories with `go tool covdata`, and renders the combined profile with splint through the templates in `docs/coverage/`. The `benchmarks` suite holds the pinned, parallel and memory benchmark runs. A bench sweep costs minutes of pinned CPU and answers a performance question, which keeps it out of the development gate. Durable numbers land as curated tables in [Allocation and performance](allocation-performance.md).

The `mysql` and `postgres` services are test infrastructure. `test-database.php` queries every dialect, and sqlite alone would miss a dialect divergence. The integration suite's `compose.yml` includes both service files, starts them before the run and tears them down when the run ends.

## The jobs outside the default pipeline

`setup` installs the tools `atkins.yml` calls by name, `splint` and `ruleslint`, at the revision their repository holds. The repository changes them. A tag would lag a fix made for a job here.

`publish` shadows the `publish` alias the release skill contributes. `atkins publish` attaches everything a release holds, the binaries included. `release:publish` keeps its name. Run `atkins bake` and `atkins gen` first: the release skill creates a release for an existing tag and never creates the tag. `bin/` plus three generated documents are in `.gitignore` for the same reason.

The shared release skill builds through docker and names one tag. `release:notes` and `release:binaries` read git instead: every tag without a release, built from its source with `go build` alone. `scripts/release.sh --help` states the flags.

`bake` owns the image. It builds `docker/Dockerfile.build` for `linux/amd64` and `linux/arm64`, tagged `titpetric/phpscript:latest`, a tag that follows `main` and is unstable. `atkins deploy` publishes it. A release sets `TAG` before that push.

The first run creates the `docker-container` builder `phpscript`, because the default driver pushes a single platform. `bake` runs one `docker buildx bake` that builds both platforms into the builder's cache, and `atkins deploy` pushes `latest-amd64` and `latest-arm64` as separate images. A source change reuses the Go module and compile caches through the mounts in the Dockerfile.

## The supply chain

`sca:vuln` runs `govulncheck` over the module and fails on a vulnerability the binary reaches. The command names the tool version. The job runs it with `go run`, which leaves the module's own requirements alone.

An SBOM describes one artifact. This repository publishes two, a static binary and a container image, and each takes its document from the build that produced it.

`scripts/release.sh` writes a CycloneDX document beside every binary it builds. The document reads the build metadata inside the binary. It names the modules the linker kept and the Go version that built it. A module the source tree never links stays out. A release holds one document per binary, `<name>-<goos>-<goarch>.cdx.json`. The tag supplies the version that license detection reads.

The image takes its document from BuildKit. Both targets in `docker-bake.hcl` declare `attest = ["type=sbom"]`, which makes `atkins deploy` attach an SPDX document to the manifest it pushes. The registry keeps the document alongside the image. A pull by digest brings both:

```sh
docker buildx imagetools inspect titpetric/phpscript:latest-amd64 \
  --format '{{json .SBOM}}'
```

The image document covers the Alpine packages and the binary, and the release document covers the binary alone. A consumer that pulls the image reads the attestation. A consumer that downloads the binary reads the release asset.

## Generation

Generated files are in git. `test:introspection` rewrites them in the default pipeline. Hand-written reference pages link them, and `docs/reference/README.yml` registers them.

| File                                            | Written by                |
|-------------------------------------------------|---------------------------|
| `docs/reference/README.md`                      | `php README.php`          |
| `docs/reference/extensions/implemented-apis.md` | `scripts/list-apis`       |
| `docs/reference/extensions/go-imports.md`       | `scripts/docs-go-imports` |

The listings read the runtime the build binds. `scripts/docs-go-imports` renders the rows `phpscript list --runtime=go --bindings --json` prints, with the prose around them in `go-imports.md.tpl`, near the page.

The index comes first, the markdown second. The index is a Go file the next build embeds: a shipped binary holds no source tree, and `phpscript list --classes` answers out of the index. `scripts/list-apis --index` writes that file and takes no redirection, which would truncate the bytes the compiler is about to embed. The job ends with `splint fix --markdown ./...`. Each generator emits an unpadded table, and the formatter repads it, leaving a generated file dirty after every run.

The test suites outside the repository write the fixture and coverage reports under their `dist/` directory. `atkins release:docs` attaches them to the release when they are present. Do not commit one.

The coverage suite reads the same `docs/coverage/*.md.tpl` templates. `splint coverage` knows the Go source alongside the profile, which lets a row hold the cognitive complexity and the line count next to the percentage, sorted, in markdown tables. The per-package summary serves a reader scanning the shape, while the per-function detail serves somebody hunting the gap.

Each release asset keeps its basename. `docs/coverage/phpscript.md` links `phpscript-detail.md` by a bare filename, and gh serves a tag's assets from one flat directory. The link resolves between two assets by the names this table records. The part after `#` in an `assets` entry is gh's display label, which keeps the list readable, and renames nothing.

## The linters

`splint ./...` runs bare, over all rules at all severities: one finding fails the run. It had a ratchet over `scripts/splint-baseline.json` until the tree reached zero. A baseline records the findings of the commit that writes it: eighteen files over the length limit stayed there while nobody lowered the number, and the count drifted above the recorded number without failing anything. The target for each rule is zero.

vale keeps its gate: its exit status reads a rule's level alone. Write-good rules at `level: warning` printed 4,606 findings and passed. [`scripts/vale-gate.sh`](../scripts/vale-gate.sh) states the reasoning. Its baseline holds no rule at all.

`ruleslint` reads `.ruleslint.conf`: every file under `stdlib/go/bindings` binds one import path from `init()`, with the names inside the installer closure `runner.RegisterNamespace` takes. A file declares no package-level `const`, `var` or `type`: the init body names the area and nothing outlives the call. The principle is the tree's: the tree avoids package state, and a table belongs to the function that reads it.

`docpaths-gate` fails a document that names a source file in an inline code span or a relative link. Files move and packages reorganize, and no prose linter reads the tree. A document links the generated reference instead. [`scripts/docpaths-gate.sh`](../scripts/docpaths-gate.sh) holds the rule.

`bindlint` is the house rule splint cannot see. A binding that points at `*model.Array` or `*model.Object` answers for the values the interpreter built and refuses the Go slice, map or struct another binding returned. [Allocation and performance](allocation-performance.md) states the rules it reads.

`lint` runs over markdown the formatter has already settled. A finding there is prose, not padding.

## Fixture paths

`phpscript test ./...` runs a tree. `phpscript test .` matches only the fixtures directly in the directory and can silently pass. Every job writes the `./...`: a job that omits it points at a directory of folders and passes over nothing.

Each suite in `phpscript-tests` writes out `./tests/...` for the fixture matrix. A divergence between the two Go runtimes, or between phpscript and php itself, fails the suite.

The lifecycle check drives the server like an operator: a real process, a real pidfile, a real signal. No fixture reaches any of that. What matters most: the pidfile names the running process, and a refused reload leaves it serving. A Go test in the same process cannot reach either.

## The inlined commands

The pipeline names its commands directly. A job changes here and nowhere else. Test artifacts belong to the suites in `phpscript-tests`, which keep them under their `dist/` directories.

`splint fix ./...` runs one pass over the source data model: every import block grouped and ordered, an import nothing reaches taken out, an import a name needs put in. `go mod tidy` follows it. `splint fix --markdown ./...` rewrites the documents and leaves the Go alone.

`lint` checks no formatting. The formatter settles a heading level, a list marker, a run of spaces, and takes no configuration. A check would report a file nobody had run the formatter over. vale runs from the repository root, where it finds `.vale.ini` and `.vale/styles`. The root also reaches the Go doc comments, which answer to the same prose rules as a document. `scripts/vale-gate.sh` runs where the repository holds one.
