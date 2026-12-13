# `phpscript test <path>...`

Discover and run fixtures, both the `.phpt` document and the `_test.php` body with its `_test.txt` output. A run without a path searches the current directory. The command prints each result as it completes, in a colored table in a terminal and in Markdown when a redirect takes the output.

It also accepts the [global flags](README.md#global-flags): `-f`, `-w`, `--include`, `-v`, `--cpuprofile`, `--memprofile`, `--cover`, `--coverfile` and `--covermode`. The flags below belong to this command.

A `phpscript.yml` in the fixture tree supplies the defaults for the run. A suite that needs a bootstrap, a connection or a schema names it in that file, off the command line. See [Test suites](../configuration.md#test-suites) for the block. The paragraphs below name the flag each key defaults.

A directory path alone is not recursive. `./...` walks a tree. A path that matches no fixture is an error, making a silent pass impossible.

```bash
phpscript test tests/fixtures/...
phpscript test tests/fixtures/arrays
phpscript test tests/fixtures/arrays/array_indexing.phpt
```

The run answers with one row per folder resolved from the arguments. A tree of a few hundred fixtures is a few hundred passing rows. Reading them is not the point. A reader needs the folder holding the failures. The run prints the failures themselves below the table either way.

```text
| Path                      | Fixtures | Passed | Failed |
| ------------------------- | -------- | ------ | ------ |
| tests/fixtures/arithmetic | 21       | 21     | 0      |
| tests/fixtures/arrays     | 19       | 19     | 0      |
```

Add `--verbose` (`-v`) for the fixture tables: one table per folder, with the folder name as the header of the fixture column, each followed by that folder's subtotal. `--output` (`-o`) writes those tables with or without `-v`. A checked-in report is the same file either way.

Use `--count N` (`-c`) to run each fixture N times and report the N runs in one row, or `--time D` (`-t`) to repeatedly run each fixture for at least duration D. Both flags together select benchmark sampling: each fixture prints N rows, each an independent sample that runs for at least D. The `Count` column is the number of fixture executions completed during that sample. With `--time`, `P50`/`P95`/`P99` report per-operation latency in microseconds so the wall-clock sample window is not mistaken for a single-run duration. `GC Runs` reports completed Go garbage-collection cycles as `N (M%)`, where M is their share of the fixture execution count for that row, shown to two decimal places.

```bash
phpscript test -c 5 tests/fixtures/...
phpscript test -t 1s tests/fixtures/...
phpscript test --count 5 --time 1s tests/fixtures/...
```

Use `--parallel N` (`-p`) to run up to N fixtures in each area concurrently. Output remains in discovery order. Fixtures that share external state can set `serial: true` in their metadata to run as a barrier between parallel batches. `--profile` and parallel execution do not combine, because Go's allocation counters are process-wide and the runner cannot charge them to one concurrent fixture. `test.parallel` is the configuration key, which only the file containing the run may set.

Use `--profile` to add per-operation allocation and byte counts. `--json` writes a machine-readable report to stdout (no table).

Use `--cache` to say the reach of a parsed include and of a compiled expression. `worker`, the default, keeps one set of caches plus one runtime per worker loop, reused by the fixtures that worker runs serially. A run's memory scales with `--parallel`, not with the fixture count. `off` builds a set per fixture run and drops the set, plus its runtime, when the run ends: a clean state, at the cost of re-parsing the statements the caches would have kept. There is no `shared` mode. The worker loop already does. A run without `--parallel` has a single worker. `test.cache` is the configuration key.

```bash
phpscript test --cache=off tests/fixtures/...
```

Use `--cover` to measure statement coverage on the phpscript runtime, in the format `go test -coverprofile` writes with the PHP files as the entries. `--covermode` picks what the profile records, named as the go test flag names it: `count` counts executions with an atomic increment and writes `mode: count`, while `atomic` marks a line covered once with a compare-and-swap and writes `mode: atomic` with a count of 0 or 1. `count` is the default. The profile lists every file `get_included_files` reports and an included file's unexecuted statements appear at count zero. `--coverfile FILE` names the profile, implying `--cover` and defaulting to `phpscript.cov`, and `--split` also writes each fixture's own coverage next to it as `<fixture>.cov`. Coverage is a property of the interpreter alone: under `--matrix` only the runtime column collects, since flatstack is a performance-oriented backend without coverage support and the `php` column is another process. The benchmark flags `--count` and `--time` do not combine with coverage. A count reports how often the fixture reached a line, saying nothing about benchmark replays.

With `--cover`, the folder summary prints the two counts that answer different questions. `Files` is how many of the PHP files the folder's fixtures load run at all, which shows where the suite has not looked. `Lines` is how many statements in them ran, which shows how thoroughly it looked at the rest. A folder's suite scoring 8% of files and 90% of lines tests one corner. Neither number alone would show that. Both columns read `N/M (J%)`. A folder whose fixtures loaded no separate PHP file has nothing to measure and reports `-`.

```text
| Path                    | Fixtures | Passed | Failed | Files      | Lines      |
| ----------------------- | -------- | ------ | ------ | ---------- | ---------- |
| tests/fixtures/includes | 3        | 3      | 0      | 2/4 (50%)  | 3/10 (30%) |
| tests/fixtures/oop      | 24       | 24     | 0      | 2/2 (100%) | 9/9 (100%) |
```

The run charges each file to the folder whose fixtures loaded it. Each fixture's own directory is the include root. Two folders including the same relative path each include their own copy.

With `-v`, each fixture table gains a `Coverage` column for the PHP that fixture loaded, not for the `.phpt`. Every folder that loaded a file gets a per-file section below the tables, naming each unvisited file.

```text
## coverage: tests/fixtures/includes

tests/fixtures/includes/counter.php           2/2 lines covered 100.0%
tests/fixtures/includes/modules/functions.php 0/6 lines covered   0.0%
```

`--cover` takes a mode. Bare `--cover` means `--cover=line`: write the profile, and under `-v` print the one-line percentage below the tables. That percentage measures the written profile, which counts the `.phpt` entrypoints. The tables leave them out. Printing both without `-v` would invite a comparison between two numbers answering different questions. `--cover=func` and `--cover=file` still write the profile, but own stdout with a coverage report in the format `go tool cover -func` prints: one row per declared function. A method appears as `Class::method`, a file's top-level code as `{main}`. The other form reports one row per file. Each row reports a statement-weighted percentage. A `total:` row ends the report. The report covers the application sources and excludes the `.phpt` fixtures themselves, being the tests. A file or function having no runnable statement (an interface, a class of pure declarations) reports the adjusted 0/0 as 100%: no statement remains uncovered, and the row contributes no statements to the total. A report mode drops the fixture tables so the report pipes clean (failures go to stderr, `-o` still writes the Markdown tables), which also rules out combining one with `--json`.

```bash
phpscript test --cover tests/fixtures/...
phpscript test --coverfile phpscript.cov --split tests/fixtures/...
phpscript test --cover=func --include vendor/autoload.php
```

Use `--output FILE` (`-o`) to write the same tables to a file as Markdown while the terminal output continues as normal. The file ends with a summary table of per-folder totals. `--matrix`, `--profile`, `--count` and `--time` all contribute their columns to it.

```bash
phpscript test --matrix --skip-php=false -o docs/test-fixtures.md tests/fixtures/...
```

`--skip-php` is the default: a matrix reports the two built-in runtimes and leaves the `php` binary out. The column leaves the table. No `SKIP` appears per row. `--skip-php=false` runs the `php` oracle and its column returns. A skipped column says the machine has no `php`. This flag says do not ask. `test.skip_php` is the configuration key.

Use `--matrix` to run every fixture through every runtime (the flat bytecode engine and the default interpreter, plus the `php` binary under `--skip-php=false`), reporting one row per fixture with a cell per runtime. The matrix honors all other `test` flags, and the benchmarking flags add their columns after the runtime columns. Those numbers are the default runtime's: a row reports one cost column across three runtimes. Per-runtime cost stays available in `--json`. The matrix reports `SKIP` for a fixture that opts out of a runtime and for a runtime that is not installed. Anything else that is not a pass fails the run, and the command exits non-zero.

```bash
phpscript test --matrix --skip-php=false tests/fixtures/...
phpscript test --matrix --skip-php=false -v tests/fixtures/...
```

| arrays              | Flat stack | Runtime | PHP  |
|---------------------|------------|---------|------|
| array_indexing.phpt | PASS       | PASS    | PASS |
| sort.phpt           | PASS       | PASS    | PASS |

| bindings          | Flat stack | Runtime | PHP  |
|-------------------|------------|---------|------|
| storage_list.phpt | PASS       | PASS    | SKIP |

The matrix follows the same rule as a plain run. Without `-v`, the matrix prints the folder summary. `-v` restores the tables above and prints the failure of each runtime in continuation rows below its fixture. A continuation row leaves the fixture column empty and it reads as part of the row above it.
