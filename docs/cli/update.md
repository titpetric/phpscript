# `phpscript update [reference...]`

Re-check the packages in `phpscript.sum` and vendor any newer release.

It also accepts the [global flags](README.md#global-flags): `-f`, `-w`, `--include`, `-v`, `--cpuprofile`, `--memprofile`, `--cover`, `--coverfile` and `--covermode`. The flags below belong to this command.

| Flag    | What it does                                                   |
|---------|----------------------------------------------------------------|
| `--sum` | The sum file to read and write. Default `phpscript.sum`.       |
| `--ext` | The directory that holds the vendored packages. Default `ext`. |

```bash
phpscript update
phpscript update github.com/titpetric/minitpl
```

With no argument the command re-checks every package. A reference argument limits it to that package.

A git package resolves the newest release tag, or the head of the default branch when the repository has no tag, the same way `install` does. A package at the newest release stays untouched.

An archived package sends `If-None-Match` and `If-Modified-Since`, built from the validators the last fetch saved. A `304 Not Modified` response leaves the package unchanged. The command hashes a `200` response and compares it with `vcs_ref`. An archive that did not change writes nothing.

The command rewrites `phpscript.sum` and the class map (`ext/autoload.json` and `ext/autoload.php`) once at the end, and prints one line per package. The command fetches no `vcs: local` entry. It scans that tree into the map.
