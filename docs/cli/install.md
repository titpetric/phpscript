# `phpscript install <reference>...`

Fetch a package into `ext/`, record it in `phpscript.sum`, and regenerate the class map beside it.

It also accepts the [global flags](README.md#global-flags): `-f`, `-w`, `--include`, `-v`, `--cpuprofile`, `--memprofile`, `--cover`, `--coverfile` and `--covermode`. The flags below belong to this command.

| Flag    | What it does                                                   |
|---------|----------------------------------------------------------------|
| `--sum` | The sum file to read and write. Default `phpscript.sum`.       |
| `--ext` | The directory that holds the vendored packages. Default `ext`. |

```bash
phpscript install github.com/titpetric/minitpl/code
phpscript install git.cdn.si/titpetric/mdedit
phpscript install 'https://cdn.si/acme/app.tgz?token=...'
```

## References

A git reference is `host/owner/repo`, with an optional sub-path after the repository name. `github.com/titpetric/minitpl/code` vendors the `code` tree alone at `ext/github.com/titpetric/minitpl/code/`. The repository layout stays under `ext/`.

The clone URL comes from the host. GitHub clones over HTTPS, `git.cdn.si` over SSH on port 2222, and every other host over HTTPS. The session supplies the credentials.

An archive reference is an `http` or `https` URL to a `.tgz` or `.tar.gz` file. The reference drops the scheme, the query and the extension: `https://cdn.si/titpetric/mdedit.tgz?sig=...` installs under `ext/cdn.si/titpetric/mdedit`. The full URL, parameters included, stays in `phpscript.sum` for `update`.

## Version policy

A git package takes the newest release tag, ordered by `MAJOR.MINOR.PATCH`. A prerelease tag is not a release. Install skips it. A repository with no release tag trails the head of its default branch, `main` when it exists.

There is no version argument. A package is the newest release or the branch head, and `update` moves it forward.

## phpscript.sum

```yaml
packages:
- reference: github.com/titpetric/minitpl
  vcs: git
  vcs_path: code
  vcs_ref: v1.3.5
- reference: cdn.si/titpetric/mdedit
  vcs: archive
  vcs_path: https://cdn.si/titpetric/mdedit.tgz?sig=...
  vcs_ref: 9f2c0d...
```

`vcs` is `git` or `archive`. `vcs_path` is the requested sub-path, `.` for the repository root, or the full archive URL. `vcs_ref` pins the release: a tag name, a full commit hash when update trails the branch, or the full sha256 of the archive body.

## The class map

The command scans every `.php` file below `ext/` and below each local root [`phpscript use code`](use.md) recorded, and maps each class and interface name to its file. It writes two files. `ext/autoload.json` is the map the runtime reads. `ext/autoload.php` holds the same map as literal PHP and registers one `spl_autoload_register` callback:

```php
require 'ext/autoload.php';

$compiler = new MiniTPL\Compiler();
```

Both `phpscript` and `php` resolve the same names from the same map. A class below a root that the map does not name yet still resolves: the runtime scans the roots on the first miss.

## Cache

`phpscript` keeps a bare clone of each repository at `~/.cache/phpscript/vcs/<reference>`. The archive cache is `~/.cache/phpscript/archive/`. Removing the cache costs a fresh clone on the next install.
