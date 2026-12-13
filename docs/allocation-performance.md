# Allocation performance in bindings

phpscript has no marshalling layer. Reflection invokes a registered Go function, and the call boxes whatever it returns into `any` and passes it to the VM, which dispatches on the dynamic type. `foreach`, `$x[0]`, `$m["key"]`, `$obj->field` and `$obj->method()` all work against native Go values through reflection fallbacks.

That freedom has this consequence: **a binding pays for the value it builds, not for the type it declares.** Returning `any` costs nothing. Building a `*model.Array` costs a lot.

This document states the guideline and its reasoning, with a checklist of every binding.

## The measured baseline

All numbers from the binding benchmarks on an Intel N150, Go 1.27. The "call" benchmarks drive the real reflection return path (`runner.invokeAny` -> `runner.firstReturn`) and the floor the table reports is `reflect.Value.Call` itself. That floor applies only to signatures outside the `invokeFast` type switch, which covers the shapes a runtime survey finds the stdlib registers most - `func(string) any`, `func(string) bool`, `func(string) int64` and including the trim/sprintf variadic families. A covered shape dispatches directly, paying no reflect allocations.

The switch matches a whole signature and **adding an error return moves a binding off the fast path** unless the switch lists the error-returning spelling too. That change is invisible at the call site. No test fails for it: `sprintf` declares `func(string, ...any) (string, error)` since it stopped handing its arguments to `fmt`. A spelling the switch does not list dispatches through `reflect.Value.Call`. A change to a registered function's arity is a change to its dispatch path, which `BenchmarkDispatchSprintf` against `BenchmarkDispatchBaseline` prices.

Same five-element list, five representations:

| Return shape                 | B/op | allocs/op | ns/op |
|------------------------------|-----:|----------:|------:|
| `[]string`, no copy          |   48 |         2 |   254 |
| `[]string`                   |  128 |         3 |   328 |
| `any` holding `[]string`     |  144 |         4 |   313 |
| `[]any`                      |  208 |         8 |   469 |
| `*model.Array`               |  408 |        11 |   724 |
| `any` holding `*model.Array` |  424 |        12 |   814 |

Five rows of two columns, the database shape:

| Return shape                     | B/op | allocs/op | ns/op |
|----------------------------------|-----:|----------:|------:|
| `[]map[string]any`               | 1856 |        18 |  1635 |
| `*model.Array` of `*model.Array` | 2648 |        36 |  2750 |

`explode(",", "a,b,c,d,e")`, under this guideline and before it:

| Implementation          | B/op | allocs/op | ns/op |
|-------------------------|-----:|----------:|------:|
| `[]string` (now)        |  128 |         3 |   412 |
| `*model.Array` (before) |  488 |        12 |   765 |

The `*model.Array` rows measure `model.Array`'s list mode (see the audit at the bottom). The table keeps its ordering: a slice still beats it, with the nested database shape still a factor of ten behind in time.

## The rules

**1. Return the Go value you already have.**

```go
// Good: strings.Split already allocated exactly this.
rt.RegisterFunc("explode", func(delim, s string) []string {
	return strings.Split(s, delim)
})

// Bad: same data, 4x the allocations, plus a box per key and per value.
rt.RegisterFunc("explode", func(delim, s string) *model.Array {
	out := model.NewArray()
	for _, part := range strings.Split(s, delim) {
		out.Append(part)
	}
	return out
})
```

**2. Prefer shapes in this order.**

| Shape                          | Cost                                                           | Use for        |
|--------------------------------|----------------------------------------------------------------|----------------|
| `[]T` (`[]string`, `[]Record`) | 1 allocation, no boxing                                        | lists          |
| `map[string]any`               | 1 allocation (+ buckets)                                       | records, rows  |
| `*Struct`                      | 1 allocation, free to box                                      | single objects |
| `[]any`                        | 1 allocation + a box per element                               | mixed lists    |
| `*model.Array`                 | struct + `map[any]any` + key slice + a box per key *and* value | see rule 4     |

**3. `any` versus a concrete return type does not matter.** `firstReturn` calls `reflect.Value.Interface()` either way. The `bind_int` and `bind_int_any` rows in the table differ by one word, and neither allocates. For a slice the difference is a single 16-byte allocation. Declare whichever reads better. Use `any` when the value is genuinely polymorphic, as with PHP's `strpos` returning `false|int`.

**4. Return `*model.Array` for exactly three reasons.**

- **The script appends to a returned value.** A Go slice cannot grow through the interface value holding it, which makes `$a[] = "x"` on a returned slice an error. Element writes (`$a[0] = "x"`) and map key writes (`$m["k"] = "x"`, including new keys) do work. See `TestBindingCollectionsAreWritableInPlace`. `unset($m["k"])` on a returned map works too, while `unset($a[0])` on a returned slice renumbers what follows. See `TestBindingCollectionsUnset`.
- **Insertion order is part of the contract.** A Go map re-randomises on every `foreach`. If a script iterates a value more than once and the output must match, that value needs an `*model.Array`. That is why `json_decode` returns one for JSON objects, and the introspection listings keep theirs for the same reason.
- **Hybrid int/string keys with PHP's ordering.** Only `*model.Array` models it.

Every remaining case (projections, listings, query results, regex captures) is a read-only collection the script walks once.

**5. Take arguments as `any`.** A collection reaches a binding in two shapes: the `*model.Array` the interpreter builds for an array literal, and the Go slice or map another binding returned. `coerceArg` converts neither shape into the other. Any parameter typed `*model.Array` answers a `TypeError` for the `[]string` a script passed from `array_keys`, while one typed `[]string` answers a `TypeError` for the array literal. Read arguments through `modelutil.RangeValues` / `modelutil.LenValues` / `modelutil.IsCollection`, which handle `*Array`, slices and maps with typed fast paths. `modelutil.Keys`, `modelutil.Values`, `modelutil.Map` and `modelutil.Typed[T]` are the same read collected into a slice or a map, for a binding whose body needs the whole collection in hand.

A narrowing inside the binding is the same mistake one line later. `value.(*model.Array)` answers for the array a literal wrote and takes the other path, silently, for the map another binding returned: `setcookie` read an options bag as the positional argument list, `password_hash` refused the call outright, `strtr` returned the subject unreplaced, and `get_object_vars` and `property_exists` answered for an interpreted object and for no Go value. A narrowing needs one of four reasons the code states: a type switch with a case for the native shape, a call that reads every shape anyway, a capability a Go-native value has not got (`Append`, `Set`, `Clear`, `Int64List`: a slice behind an interface cannot grow, and `arrayTarget` holds the four mutators to the single type that can), and an error that refuses the value loudly.

`go run ./internal/cmd/bindlint .` reports a parameter of either shape and an unreasoned narrowing across every registered function, constructor and class method in the tree, with the reason it did not accept. `atkins lint` runs it and `TestRunTree` fails on a finding, keeping the tree at zero.

**6. Presize everything.** `model.NewArraySize(n)`, `make([]any, 0, n)`, `make(map[string]any, n)`. A five-element `*model.Array` built by `Append` grows its key slice 1->2->4->8: four allocations before any data. Map size hints are hints, not capacity, but they still avoid the rehash-and-copy cycle.

**7. Hoist per-call setup to package scope.** The binding closure must not construct anything built from constants (a `strings.Replacer`, a compiled `regexp`, a lookup table). The regex shims already cache compiled patterns (`regexpCache`), and `htmlspecialchars` runs one package-level `strings.Replacer`, built once.

## Why the numbers look like this

**Interface boxing is a heap allocation, with one exception.** Converting a non-pointer value to `any` calls a `runtime.convT*` helper. `convT64` returns a pointer into the runtime's preallocated `staticuint64s` array for values 0-255 and calls `mallocgc` for anything larger:

| Boxed `int64` | Allocation |
|---------------|-----------:|
| `7`           |       none |
| `4096`        |    8 bytes |

Pointers, slices headers into existing backing arrays, and maps box without a fresh allocation for the pointee. This is why `*model.Array` is expensive twice: it boxes both keys and values into a `map[any]any`.

**`map[any]any` pays for hashing too.** An interface-keyed map cannot use a compile-time-specialised hash function. It dispatches through the type descriptor at runtime. Go 1.24's Swiss Table maps improved lookup and insert throughput measurably (roughly 20-30% on microbenchmarks) but did not change that dispatch cost, and a concrete key type still beats an interface key.

**`reflect.Value.Call` allocates before your code runs.** It builds a slice for the results on every call, plus per-call preparation, which is the 2-alloc floor in the table above. The cost is long-standing and known. The mitigation is not to micro-optimise the call but to make the *returned value* cheap, and to avoid re-entering reflection more times than necessary.

**Escape analysis keeps values on the stack when it can.** A value whose lifetime the compiler can bound stays on the stack and costs nothing. An interface return defeats that, which is unavoidable at the binding boundary, but everything *inside* the binding is still eligible. Check with `go build -gcflags=-m ./stdlib`, looking for `escapes to heap` / `moved to heap`. Narrow lifetimes, avoid returning a pointer to a local, which moves it to the heap, and prefer generics over `any` in internal helpers where you know the type.

**Where the guidance stops.** Reflection through `runner.invokeAny` is the design: the project trades some throughput so that "any Go function is a PHP function without glue". The rules above recover the part of that cost which buys nothing.

Sources: [Stack Allocations and Escape Analysis](https://goperf.dev/01-common-patterns/stack-alloc/), [Avoiding Interface Boxing](https://goperf.dev/01-common-patterns/interface-boxing/), [runtime: prevent allocation when converting small ints to interfaces](https://github.com/golang/go/commit/9828c43288a53d3df75b1f73edad0d037a91dff8), [runtime/iface.go](https://github.com/golang/go/blob/master/src/runtime/iface.go), [reflect: Call is slow (golang/go#7818)](https://github.com/golang/go/issues/7818), [Faster Go maps with Swiss Tables](https://go.dev/blog/swisstable), [Memory Preallocation](https://goperf.dev/01-common-patterns/mem-prealloc/), [Escape Analysis in Go](https://blog.jetbrains.com/go/2026/07/20/escape-analysis/).

## The bigger lever (fixed)

The size of the function table is not the dominant cost. `runner.baseEnv` once rebuilt the expression environment on every `Eval`, allocating one closure per registered function. The tree holds no such symbol.

`runner` does three things that keep the table off the per-`Eval` path:

- pools evaluation environments per `Runtime` (`acquireEnv` / `releaseEnv`) and reaches the registered function's scope through a `scopeRef` indirection, with one environment serving every `Eval`.
- populates an environment with the functions an expression calls, on demand (`Runtime.installFunc`, fed by `Transpiler.Calls`), leaving the rest of the table out.
- caches the expr compile configuration per function-table generation (`Runtime.exprConfig`) and builds its type-env nature directly (`typeEnvNature`), without a reflective walk of the table.

| Runtime              | B/op  | allocs/op | ns/op |
|----------------------|------:|----------:|------:|
| full stdlib (before) | 28031 |       649 | 55986 |
| one binding (before) |  3822 |       145 | 14627 |
| full stdlib (now)    |   929 |        24 |  5562 |
| one binding (now)    |   929 |        24 |  4936 |

The two are now identical: a script pays for the functions it calls, not for the size of the table it could call from. `BenchmarkScriptEnvFullStdlib` / `BenchmarkScriptEnvMinimal` measure it.

### The compile-time type env of the expr-lang era

The third bullet dominates the tree with the runtime env fixed: `expr.Compile(src, expr.Env(typeEnv), ...)` makes expr walk the whole ~95-entry type-env map through `reflect.Value.MapKeys` + `MapIndex` + `copyVal` during **every compile**, which costs 64% of all allocations.

The obvious fix, dropping `expr.Env` entirely because PHP is dynamically typed and the comment above `Runtime.compile` claimed we compiled without type information anyway, is **wrong, and silently so**. `expr/parser.parseCall` checks the `predicates` table *before* the disabled-builtins list, and the only thing that stops expr from parsing a name as its predicate syntax is `conf.Config.IsOverridden(name)`. That check consults `Config.Env`. PHP's `count`, `map`, `filter`, `find`, `sum`, `reduce` and `sortBy` all collide. `expr.DisableAllBuiltins()` does not cover this. Without an env, `count($x)` compiles to expr's `count` predicate and never reaches the registered PHP function.

So the env stays while expr-lang compiles anything, and the per-compile cost of deriving it goes, one shared nature for all keys, without a reflective walk per key. `TestCompileMatchesExprEnv` guarded the emitted bytecode until the engine below made the whole question moot: without an expr-lang compile there is no type env, no predicate collision, no bytecode to guard.

### The run on the caller's goroutine

`Pool.Submit` runs the job on the goroutine that submitted it, borrowing one of the pre-built runtimes. The pool starts no worker goroutine per run: the submitter blocks until a runtime is free and then runs the handler itself, on the request goroutine `net/http` already started. The `free` channel holds the idle runtimes, and `slots` holds workers plus queue so a full pool blocks the caller. The worker returns to the channel after `resetExecution`.

The worker goroutine paid two costs: the context switches between the submitter and the worker, and the completion channel the submitter waited on. With the run on the caller's goroutine the call that submits it returns when the run ends. The pool reads no channel from a job.

The free list is still the channel itself, which keeps the old refusal: a run dropped before it takes a runtime holds none, while a run once started lives to its end on the caller's goroutine. The caller sees a disconnect through `connection_aborted`, the same way a handler does.

Measured on the go-runtime server, `GET /hello`, three ten-second runs:

| Pool                          | Requests per second at concurrency 1 |
|-------------------------------|--------------------------------------|
| worker goroutine per run      | 18.1k, 18.5k, 18.9k                  |
| run on the caller's goroutine | 20.0k, 20.5k, 20.5k                  |

### The closure engine

With the env fixed, the remaining eval cost is the VM's dispatch itself: every helper call pays an OpCall argument slice, the adapt() indirection, a defer/recover, even though the transpiler only ever emits a fixed vocabulary:

- literals and `v_` identifiers
- the pure `__*` helpers with constant op strings
- `&&`, `||`, `!` and the ternary

The engine compiles the tree into a chain of typed Go closures that call `phpArith`, `phpCompare` and friends directly, with a single panic guard per evaluation covering every call in the chain. The technique is expr-cls's (guamoko995/expr-cls compiles expressions to typed closure chains). Its API takes a struct-typed env fixed at compile time, which PHP's per-expression variable map rules out and the technique is rebuilt over the model AST. It lands as a fast path in front of the expr-lang pipeline and replaces it outright once its coverage is total. Calls that re-enter the interpreter (`__call`, `__get`, registered functions) stay env lookups, and the `[]any` slice their variadic signature requires is the allocation that remains.

The closure compiler binds variables by slot, not by map: it assigns each per-evaluation identifier an index, and Eval fills a pooled `[]any`, without an env map to layer and delete on release. With the engine in place, map writes, deletes and hashing still account for half the profile. Functions and helpers still resolve through the persistent base map.

Measured pinned in one sweep while both engines existed, closure against the same program's bytecode path:

| Eval                     | B/op | allocs/op | ns/op |
|--------------------------|-----:|----------:|------:|
| `$a + $b` (VM)           |  480 |        13 |  2013 |
| `$a + $b` (closure)      |    0 |         0 |   118 |
| ternary+call nested (VM) | 1865 |        52 |  7677 |
| nested (closure)         |    0 |         0 |   245 |
| `strlen($s)` (VM)        |  152 |         6 |   902 |
| `strlen($s)` (closure)   |   16 |         1 |   216 |

The binding call's one remaining allocation is the variadic argument slice. The same profile showed two boxing allocations, fixed for both engines: `nameCallError` allocated its `errors.As` targets on every successful call (fixed with a nil guard), and `phpval.Key` reboxed the string and int64 keys it returns unchanged.

End to end, with IO-bound fixtures unchanged. Each source pays the closure build once, and the same caches as the bytecode amortise it.

| Measure                                     | Before  | After    |
|---------------------------------------------|--------:|---------:|
| `BenchmarkScriptExprHeavy` B/op             | 332 KiB |  5.4 KiB |
| `BenchmarkScriptExprHeavy` sec/op, relative |   10.7x |     1.0x |
| Fixture suite median per-op, relative       |    1.4x |     1.0x |
| Closure build per source, allocs            |       0 |      +20 |
| Closure build per source, B                 |       0 | +0.8 KiB |

The compile path took the same exit: `runner/expr/direct.go::CompileExpr` walks the model AST and builds the closure chain without source text. One compound expression compiles at:

| Compiler                                                                                                                                                                                                                                                                                                                                                                                                                                                               | sec/op | allocs/op |
|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-------:|----------:|
| `CompileExpr` over the model AST                                                                                                                                                                                                                                                                                                                                                                                                                                       | 1.6 us |        37 |
| the transpile pipeline                                                                                                                                                                                                                                                                                                                                                                                                                                                 |  28 us |       187 |
| `ExprCache.byExpr` shares compiles across runtimes by node identity. With the direct compiler covering the whole expression vocabulary, a full fixture-suite profile holds zero expr-lang frames, and the tree keeps no pipeline: no transpiler, no type env, no bytecode VM and no expr-lang dependency. The `.phpt` fixtures, whose expected output is php's own and whose matrix runs every fixture on the interpreter, flatstack and php, are the semantic oracle. |        |           |

## The fixture suite

A worker parses a folder once, registers each runtime once and runs the fixtures. One worker at `GOMAXPROCS=1`, the restriction a php process holds too, covers the 329 fixtures in 26 folders.

Four costs sat between the worker and the fixtures:

- `Runtime.Reset` cleared the include and expression caches between fixtures. The precompile pass reached the first fixture and each later body and include parsed again. `Runtime.ResetSession` clears declarations and keeps the caches.
- `Precompiler` ran two collections per pass to fill `IncludeCache.Precompiled()`, a heap figure no fixture run reads. `Precompiler.SkipAccount` skips the pair and leaves the figure at zero.
- A plain run normalized an empty `--covermode` to `count`. The command reads a non-empty mode as an implicit `--cover`, and each fixture ran on the covered engine.
- `suites.resolve` compared suite directories with `filepath.Abs`, a call into `os.Getwd` and a stat of the path, once per suite per directory level per fixture. The suite precomputes the absolute directories once.

A worker keeps one runtime across folders. `Runtime.RebindRoot` swaps the filesystem, cache and class map. `tests.ReleaseGroup` drops the folder's caches at its end.

The before column builds `HEAD` in a snapshot directory. The after column is this tree. Both run `tests/fixtures/...` at `GOMAXPROCS=1`.

| Measure                                    | Before  | After   |
|--------------------------------------------|--------:|--------:|
| wall clock, no profiling                   | 0.31 s  | 0.18 s  |
| wall clock, with the CPU and heap profiles | 0.35 s  | 0.19 s  |
| CPU under the profile, sampled             | 310 ms  | 150 ms  |
| fixture time, `--profile` sum              | 233 ms  | 146 ms  |
| allocations, `--profile` sum               | 343,294 | 277,961 |
| allocated bytes, `--profile` sum           | 60.3 MB | 38.6 MB |
| peak RSS, no profiling                     | 47 MB   | 38 MB   |
| engine a plain run selects                 | covered | runtime |

The `--profile` sum reports a per-fixture share:

| Per fixture       | After  |
|-------------------|-------:|
| allocations       |    845 |
| allocated bytes   | 117 KB |

The remaining CPU frames are the fixtures' own work:

| Frame                              | Flat  |
|------------------------------------|------:|
| `blowfish.encryptBlock`            | 20 ms |
| `go-yaml` frontmatter decoding     | 20 ms |
| `argon2.blamkaSSE4`                | 10 ms |

The password fixtures own the first and third. A body parses once per folder, the floor for a run that reads them all.

The worker cache against a clean run:

| Cache scope | Wall clock |
|-------------|-----------:|
| `worker`    |     0.19 s |
| `off`       |     0.23 s |

The cache saves a second parse where a folder's fixtures share an include. The precompile fills one cache for the folder.

The fixture benchmarks price both paths:

| Benchmark                     | ns/op     | B/op    | allocs/op |
|-------------------------------|----------:|--------:|----------:|
| `BenchmarkFixtureRunRuntime`  |    39,500 | 9.97 KB |       195 |
| `BenchmarkSingleShotRuntime`  |   282,000 |  136 KB |     1,596 |
| `BenchmarkSuiteGroupRuntime`  | 10,400,000 | 4.26 MB |    48,650 |

A fixture on a warm worker costs less than one on a fresh runtime. The runtime build and the parse happen once.

### The php column

Plain `phpscript test` runs the interpreter alone. `--matrix` adds flatstack and the `php` binary, one process per fixture. `test.skip_php` defaults to true. `--matrix` reports the two built-in engines unless `--skip-php=false` names php. One matrix run of the suite:

| Matrix column | Time   |
|---------------|-------:|
| flatstack     | 166 ms |
| interpreter   | 136 ms |
| php           | 5,900 ms |

The php column dominates the matrix run. An application pipeline passing `--matrix` keeps the default and leaves php out.

## How to measure

The binding benchmarks define one binding per return shape, assert the semantics and measure the cost at three levels:

```sh
go test ./tests/ -run TestBinding -count=1
go test ./tests/ -run XXX -bench 'BenchmarkConstruct' -benchtime 200000x  # the value alone
go test ./tests/ -run XXX -bench 'BenchmarkCall'      -benchtime 200000x  # + reflection return path
go test ./tests/ -run XXX -bench 'BenchmarkScript'    -benchtime 20000x   # + the VM
```

When changing a shape, keep the old implementation as a second binding (`bind_explode_legacy` next to `bind_explode_native`) so the benchmark measures the change.

## TODO: binding audit

Every registered function and class, its return shape, and whether that shape is optimal. Regenerate the function list with `go run ./scripts/list-apis`, and discover Go signatures with `go doc -short -u ./stdlib`.

Legend: **OK**: optimal, no change needed. **OK (by design)**: allocates, but the allocation buys required semantics. **TODO**: a real improvement is available.

### Arrays

| Binding            | Returns                                                | Status                                                                                                                                                                                                                               |
|--------------------|--------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `array_column`     | `[]any`, presized, or `*model.Array` with `$index_key` | OK (by design): the keyed form holds hybrid int/string keys (rule 4). The binding reads rows through `modelutil.RangeValues` and the `[]map[string]any` of `Database::get_all` needs no conversion                                   |
| `array_filter`     | `(*model.Array, error)`, presized                      | OK (by design): preserves keys, holes included                                                                                                                                                                                       |
| `array_flip`       | `*model.Array`, presized                               | OK (by design): the values become keys, normalised through `phpval.Key`                                                                                                                                                              |
| `array_key_exists` | `bool`                                                 | OK: constant time on `*model.Array` and `map[string]any`, a walk on any other shape                                                                                                                                                  |
| `array_keys`       | `[]any`, presized                                      | OK                                                                                                                                                                                                                                   |
| `array_map`        | `([]any, error)`, presized                             | OK                                                                                                                                                                                                                                   |
| `array_merge`      | `*model.Array`, presized                               | OK (by design): merges string keys. This binding refuses `[]any` for the all-lists case: with `model.Array` in list mode it measures 8 allocs either way, and the slice cannot serve `$x = array_merge($a, $b); $x[] = "z"` (rule 4) |
| `array_reduce`     | `(any, error)`                                         | OK: one accumulator value, no intermediate collection                                                                                                                                                                                |
| `array_reverse`    | `[]any`, presized, or `*model.Array` when keys survive | OK (by design): `$preserve_keys`, or any string key, needs ordered keys (rule 4); an all-integer-keyed array renumbers to a plain list                                                                                               |
| `array_slice`      | `[]any`, exact size                                    | OK                                                                                                                                                                                                                                   |
| `array_splice`     | `([]any, error)`                                       | OK (by design): resizes its argument and it requires `*model.Array` and now errors instead of panicking on a slice                                                                                                                   |
| `array_sum`        | `any` (`int64` or `float64`)                           | OK (by design): PHP's return type, promoting to `float64` at the first float or on overflow                                                                                                                                          |
| `array_unique`     | `*model.Array`, presized                               | OK (by design): preserves keys                                                                                                                                                                                                       |
| `array_values`     | `[]any`, presized                                      | OK                                                                                                                                                                                                                                   |
| `compact`          | `map[string]any`                                       | OK                                                                                                                                                                                                                                   |
| `count`            | `int64` via `modelutil.LenValues`                      | OK                                                                                                                                                                                                                                   |
| `in_array`         | `bool`                                                 | OK                                                                                                                                                                                                                                   |
| `range`            | `[]any`, presized                                      | OK: the binding computes the element count up front and a float range neither reallocates nor accumulates rounding error                                                                                                             |
| `usort`            | `bool`, sorts `*model.Array` or a Go slice in place    | OK                                                                                                                                                                                                                                   |

### Array sorting

The key-preserving half of the sort family. `sort`, `rsort` and `usort` only permute values and `sortValues` can sort a Go slice in place through the backing array. These six move the key with the value, which means rebuilding the array: `arrayEntries` snapshots the pairs, the sort orders the snapshot, then `Clear` plus `arrayReplay` in restore mode writes every pair back with `Set`. `Append` would hand out fresh integer keys and quietly turn the call into `sort()`.

Cost is a single `[]arrayEntry` of `n` pairs per call, plus the map and key slice if the sorted key order pushes the array out of list mode. The sort orders the snapshot, not the live storage, and the rewrite never iterates the region it overwrites. `array_shift` snapshots for the same reason.

All six require a `*model.Array` and error on a native Go slice, following `arrayTarget` (`array_splice`, `array_shift`). A Go slice has no keys to preserve, and sorting a slice would be `sort()` under another name.

| Binding  | Returns                                           | Status                                                                                       |
|----------|---------------------------------------------------|----------------------------------------------------------------------------------------------|
| `ksort`  | `(bool, error)`, rebuilds `*model.Array` in place | OK (by design): one snapshot of `n` entries, then a `Set` per entry                          |
| `krsort` | `(bool, error)`, rebuilds `*model.Array` in place | OK (by design): as `ksort`, comparing the other way round                                    |
| `asort`  | `(bool, error)`, rebuilds `*model.Array` in place | OK (by design): as `ksort`, comparing values                                                 |
| `arsort` | `(bool, error)`, rebuilds `*model.Array` in place | OK (by design): as `asort`, comparing the other way round                                    |
| `uasort` | `(bool, error)`, rebuilds `*model.Array` in place | OK (by design): `rt.Callable` resolves the comparator once per call, not once per comparison |
| `uksort` | `(bool, error)`, rebuilds `*model.Array` in place | OK (by design): as `uasort`, comparing keys                                                  |

### Strings

| Binding                                                                      | Returns                              | Status                                                                                                                                                                  |
|------------------------------------------------------------------------------|--------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `explode`                                                                    | `[]string` from `strings.Split`      | OK                                                                                                                                                                      |
| `implode`                                                                    | `string`, `[]string` fast path       | OK                                                                                                                                                                      |
| `htmlspecialchars`                                                           | `string`                             | OK: the `strings.Replacer` is a package-level `var`; a per-call rebuild costs 11 allocs against 2                                                                       |
| `crc32`                                                                      | `int64`                              | OK: the `[]byte(s)` conversion *did* escape (`crc32.ChecksumIEEE` leaks its argument). Now a package-level table plus a byte-wise loop for inputs ≤ 256 B: 1 alloc -> 0 |
| `sprintf`                                                                    | `(string, error)`                    | OK: reads PHP's format grammar and converts through `phpval`; the error slot holds the `ValueError` PHP raises, and `fastInvoker` lists the shape with it               |
| `str_replace`                                                                | `string`                             | OK: reads any collection shape                                                                                                                                          |
| `strlen`, `str_repeat`, `strtoupper`, `strtolower`, `trim`, `ltrim`, `rtrim` | `int64` / `string`                   | OK                                                                                                                                                                      |
| `substr`, `strstr`                                                           | `string` / `any`, subslices, no copy | OK                                                                                                                                                                      |
| `strpos`                                                                     | `any` (`false` or `int64`)           | OK (by design): PHP's return contract; offsets ≥ 256 cost one 8-byte box                                                                                                |
| `stream_get_contents`                                                        | `(string, error)`                    | OK (by design): `io.ReadAll` plus one string copy                                                                                                                       |
| `ucfirst`, `lcfirst`, `ucwords`                                              | `string`                             | OK: byte-wise, and the binding copies into `[]byte` only when a byte actually changes                                                                                   |
| `chr`                                                                        | `string`                             | OK: a package-level table of the 256 one-byte strings and the return is a shared constant: 1 alloc -> 0                                                                 |
| `ord`                                                                        | `int64`                              | OK                                                                                                                                                                      |
| `fnmatch`                                                                    | `bool`                               | OK: the matcher walks both strings in place with one saved backtrack point per star and it allocates nothing and a run of stars costs the same as one                   |
| `mb_strtolower`, `mb_strtoupper`                                             | `string`                             | OK: `strings.ToLower`/`ToUpper`, which return the input unchanged when no case maps                                                                                     |
| `mb_strlen`                                                                  | `int64`                              | OK: `utf8.RuneCountInString` counts in place, where a `[]rune` conversion would copy the whole string again                                                             |
| `mb_substr`                                                                  | `string`, subslice, no copy          | OK: a walk over the string finds the two byte offsets, again avoiding a `[]rune` round trip                                                                             |

### Math

PHP's numeric return types are the constraint here: `abs`, `pow`, `min` and `max` return an `any` because the type they return is the argument's type.

| Binding                 | Returns                           | Status                                                                                                                                                                                 |
|-------------------------|-----------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `abs`                   | `any` (`int64` or `float64`)      | OK (by design): PHP's return type follows the argument, decided by `phpval.Number`                                                                                                     |
| `floor`, `ceil`, `sqrt` | `float64`                         | OK                                                                                                                                                                                     |
| `round`                 | `float64`                         | OK (by design): rounds the decimal text of `strconv.FormatFloat(v, 'f', -1, 64)`, one string per call. Rounding the binary value would make `round(1.005, 2)` 1.0 and `round(2.5)` 2.0 |
| `pow`                   | `any` (`int64` or `float64`)      | OK: a squaring loop over `int64`, the same rule the `**` operator follows; only the boxed result allocates                                                                             |
| `log`                   | `float64`                         | OK: base 2 and 10 read through `math.Log2` and `math.Log10`, as PHP does                                                                                                               |
| `min`, `max`            | `any`, the winning element itself | OK: a variadic call compares the `[]any` the VM already built; `phpval.Values` reads a single collection argument                                                                      |
| `number_format`         | `string`                          | OK: one `strings.Builder` grown to the grouped length, over the digit string the rounding helper returns                                                                               |

### Encoding

| Binding                     | Returns                     | Status                                                                                                                       |
|-----------------------------|-----------------------------|------------------------------------------------------------------------------------------------------------------------------|
| `base64_encode`             | `string`                    | OK: `base64.StdEncoding.EncodeToString`, one buffer                                                                          |
| `base64_decode`             | `any` (`string` or `false`) | OK (by design): PHP's string-or-false contract. The binding presizes the output slice to `len/4*3+3` and decodes in one pass |
| `urlencode`, `rawurlencode` | `string`                    | OK: package-level `[256]bool` tables, one counting pass, then a builder grown to the exact escaped length                    |
| `urldecode`, `rawurldecode` | `string`                    | OK: the binding returns a string with nothing to decode unchanged, no builder at all                                         |
| `http_build_query`          | `string`                    | OK: reads any collection shape through `modelutil.RangeValues`, one builder grown from `modelutil.LenValues`                 |

### JSON

| Binding       | Returns                                        | Status                                                                                                                     |
|---------------|------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------|
| `json_encode` | `(any, error)` holding `string`                | OK: native shapes pass through `jsonEncodeValue` untouched                                                                 |
| `json_decode` | `[]any` for arrays, `*model.Array` for objects | OK (by design): the object case fixes one iteration order for the value's lifetime; a map would re-randomise per `foreach` |

### Regular expressions

| Binding          | Returns                                                         | Status              |
|------------------|-----------------------------------------------------------------|---------------------|
| `preg_match`     | `int64`; `$matches` is the `[]string` from `FindStringSubmatch` | OK: zero conversion |
| `preg_match_all` | `int64`; `$matches` is `[]any` of `[]string`                    | OK                  |
| `preg_replace`   | `string`, compiled patterns cached                              | OK                  |

`Regexp\Compile` and `Regexp\CompilePOSIX` are wrappers over `regexp.Compile` and `regexp.CompilePOSIX`. The binding layer adds nothing to measure: the constructor allocates the compiled expression. Each method returns the `string`, `[]string`, `[]byte` or `[][]byte` the Go method built. A `[]byte` reads as a PHP string without a conversion, and the byte shapes cost nothing extra.

### Filesystem

| Binding                                             | Returns                       | Status                                                                                                                                                           |
|-----------------------------------------------------|-------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `glob`                                              | `[]string`                    | OK: `fs.Glob`/`filepath.Glob` build the only slice; the error slot went away because PHP answers an empty array, not a throw, for a pattern that matches nothing |
| `file_get_contents`                                 | `any` (`string` or `false`)   | OK (by design): the file contents are the allocation                                                                                                             |
| `file_exists`, `mkdir`, `unlink`, `touch`, `fclose` | `bool`                        | OK                                                                                                                                                               |
| `filemtime`                                         | `int64`                       | OK                                                                                                                                                               |
| `dirname`, `basename`                               | `string`                      | OK                                                                                                                                                               |
| `fopen`                                             | `any` (`*os.File` or `false`) | OK                                                                                                                                                               |
| `fwrite`                                            | `any` (`int64` or `false`)    | OK                                                                                                                                                               |
| `chdir`, `getcwd`                                   | `bool` / `string`             | OK: both read the runtime's own field, and getcwd builds one short string                                                                                        |

### Processes

| Binding              | Returns                     | Status                                                                                                                                                     |
|----------------------|-----------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `exec`               | `any` (`string` or `false`) | OK: `cmd.Output()` allocates the captured stdout, which is the value; `$output` appends into the caller's `*model.Array` rather than building a second one |
| `system`, `passthru` | `any`                       | OK: the process writes straight through to `rt.Output()` and the binding buffers nothing; `system` keeps one line rather than the stream                   |
| `shell_exec`         | `any` (`string` or `null`)  | OK: the captured stdout is the value                                                                                                                       |
| `escapeshellarg`     | `string`                    | OK: one `strings.ReplaceAll`, which returns the input unchanged when there is no quote to escape                                                           |
| `escapeshellcmd`     | `string`                    | OK: a presized `strings.Builder`, one pass                                                                                                                 |

### Type checks

| Binding                                                                       | Returns                             | Status |
|-------------------------------------------------------------------------------|-------------------------------------|--------|
| `is_array`                                                                    | `bool` via `modelutil.IsCollection` | OK     |
| `is_bool`, `is_int`, `is_numeric`, `is_object`, `is_string`, `isset`, `empty` | `bool`                              | OK     |

### Runtime introspection

| Binding                                                      | Returns                                | Status                                                                                                                                                                                          |
|--------------------------------------------------------------|----------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `get_declared_classes`                                       | `[]string`                             | OK                                                                                                                                                                                              |
| `get_defined_functions`                                      | `map[string][]string`                  | OK                                                                                                                                                                                              |
| `get_included_files`                                         | `[]string` (defensive copy)            | OK                                                                                                                                                                                              |
| `get_include_path`, `php_sapi_name`                          | `string`                               | OK                                                                                                                                                                                              |
| `get_defined_constants`                                      | `*model.Array`, presized               | OK (by design): sorted listing                                                                                                                                                                  |
| `get_defined_vars`                                           | `*model.Array`, presized               | OK (by design): sorted listing                                                                                                                                                                  |
| `getallheaders`, `get_all_headers`, `apache_request_headers` | `*model.Array` via `runner.mapToArray` | OK (by design): sorted for determinism; `mapToArray` presizes with `model.NewArraySize`                                                                                                         |
| `phpinfo`                                                    | `(bool, error)`                        | OK                                                                                                                                                                                              |
| `token_get_all`                                              | `[]any` of `[]any`                     | OK: a `*model.Array` of `*model.Array` costs more. The binding carves triples out of chunked backing arrays and ids/lines come from a pre-boxed table: 6003 -> 1828 allocs on a 5.6 KB template |
| `token_name`                                                 | `string`                               | OK                                                                                                                                                                                              |

### Language and control

| Binding                                 | Returns                                         | Status                  |
|-----------------------------------------|-------------------------------------------------|-------------------------|
| `call_user_func_array`                  | `(any, error)`, forwards a `[]any` with no copy | OK                      |
| `func_get_args` (env helper)            | `[]any`, the frame's own slice                  | OK: zero allocation     |
| `class_exists`, `spl_autoload_register` | `(bool, error)`                                 | OK                      |
| `spl_autoload`                          | `error`                                         | OK                      |
| `function_exists`                       | `bool` (stub)                                   | OK                      |
| `exit`, `die`                           | `(any, error)`                                  | OK                      |
| `getenv`                                | `any` (`string` or `false`)                     | OK                      |
| `putenv`                                | `bool`                                          | OK                      |
| `set_include_path`                      | `string`                                        | OK                      |
| `header`                                | no value                                        | OK                      |
| `defer`                                 | `error`                                         | OK                      |
| `register_shutdown_function`            | no value                                        | OK                      |
| `start_span`                            | `*telemetry.Span`                               | OK: pointer, boxes free |

### Classes

| Binding                                          | Constructor / methods                                                                          | Status                                                                                                                                                                                     |
|--------------------------------------------------|------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `Database`                                       | `*Database`; `Get`/`GetAll` return the bridge's `map[string]any` / `[]map[string]any` uncopied | OK: the largest win in the tree. Note the trade: column order is arbitrary *per iteration* rather than fixed per row. A stable order needs an ordered row type upstream in `titpetric/pdo` |
| `Database\Migrate`                               | `*DatabaseMigrate`; `Load`/`Run` return `error`                                                | OK                                                                                                                                                                                         |
| `Mail`                                           | `(*Mail, error)`; `Send` returns `error`; the server name accepted as `any`                    | OK                                                                                                                                                                                         |
| `Session\Manager`                                | `(*SessionManager, error)`; `Get` `(string, error)`, `Valid` `(bool, error)`, `Start` `error`  | OK                                                                                                                                                                                         |
| `Session\Storage\Disk`, `Session\Storage\Memory` | pointers                                                                                       | OK                                                                                                                                                                                         |
| `SharedMemory`                                   | `*SharedMemory`; `Get`/`Count` `string`, `Incr` `int64`, `Has`/`Delete` `bool`                 | OK                                                                                                                                                                                         |
| `Regexp\Compile`, `Regexp\CompilePOSIX`          | `(*regexp.Regexp, error)`; the whole method set forwarded, uncopied                            | OK: the constructors are the Go package functions, and the binding converts no method return                                                                                               |
| `Exception`                                      | `(*Exception, error)`                                                                          | OK: a struct **value** boxes a copy and leaves `$e->message = "x"` failing with "not a writable object property". The pointer costs the same one allocation                                |

### Outside the binding layer

| Item                    | Status                                                                                                                                                                                                                                                                                                                                                                        |
|-------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `runner.baseEnv`        | **Done.** Replaced by pooled environments with on-demand function installation and a cached compile configuration; see "The bigger lever (fixed)" above                                                                                                                                                                                                                       |
| `parser.TokenGetAll`    | **Done.** See `token_get_all` above                                                                                                                                                                                                                                                                                                                                           |
| `model.Array` internals | **Done.** `Array` has a list mode: while every key is the dense sequence `0..n-1` the values stay in a `[]any` and `Array` allocates neither the `map[any]any` nor the key slice. The first key that breaks the invariant promotes it, permanently. A 5-element build went 11 -> 9 allocs, 50 elements 66 -> 57, and `Range` over a list is ~17x faster with zero allocations |
| `parser` lexer / AST    | **Done.** Operator tokens come from a package-level table of substrings instead of `string(c)` per token, the lexer presizes the token slice, and the parser carves AST nodes out of chunked backing arrays. Parsing a 10.8 KB file went 3197 -> 564 allocs                                                                                                                   |
| expr compile pipeline   | **Removed.** expr's own parser and compiler turned transpiled source into a `vm.Program`, ~48% cumulative in this audit. `runner/expr` compiles the model AST to closures directly, and the tree holds neither the round-trip nor the dependency                                                                                                                              |
| `reflect.Value.Call`    | **Remaining.** ~43% cumulative. The reflection in `runner.invokeAny` is what buys "any Go function is a PHP function with no glue"; see "Where the guidance stops"                                                                                                                                                                                                            |
