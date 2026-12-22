# `phpscript use code <path>`

Record a local code root in `phpscript.sum` and regenerate the class map over it. `install` and `update` keep the map current.

The command takes no flags: the sum is `phpscript.sum` and the class map goes below `ext/`. It accepts the [global flags](README.md#global-flags): `-f`, `-w`, `--include`, `-v`, `--cpuprofile`, `--memprofile`, `--cover`, `--coverfile` and `--covermode`.

```bash
phpscript use code app
phpscript use code vendor/titpetric/minitpl/code
```

## The entry

The command cleans the path, stores it as a `vcs: local` package relative to the application root, then rewrites the class map:

```yaml
packages:
- reference: app
  vcs: local
```

The tree stays in place. No step copies into `ext/`. `./app` and `app` record one entry. The command refuses an absolute path, a path holding `..` and a path that is not a directory.

## The class map

`phpscript use`, `phpscript install` and `phpscript update` write the class map over `ext/` and every local root:

- `ext/autoload.json` holds `roots` and `classes`. The runtime reads it for every program.
- `ext/autoload.php` holds the same map as literal PHP, for `php` and for a tree without phpscript.

The runtime searches the roots in sum order. A local root shadows a vendored file of the same class name. A class below a root that the map does not name yet still resolves: the runtime scans the roots on the first miss. `phpscript update` refreshes the map after a class moves or someone adds a file.

A tree registers its root with `use code`, then runs with no `runner.include` and no separate `spl_autoload_register()` call. See [Autoloading](../reference/namespaces/README.md#autoloading).
