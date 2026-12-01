# toolchain test case

`references.txt` names the installs, one per line. The two references exercise both hosts and both reference shapes:

```bash
phpscript install github.com/titpetric/minitpl/code git.cdn.si/titpetric/mdedit
```

- `github.com/titpetric/minitpl/code` clones over HTTPS, resolves a release tag, and vendors the `code` sub-path at `ext/github.com/titpetric/minitpl/code/`.
- `git.cdn.si/titpetric/mdedit` clones over SSH on port 2222 and vendors the whole repository at `ext/git.cdn.si/titpetric/mdedit/`.

After the install, `phpscript update` reports both packages as up to date. A small PHP script that requires `ext/autoload.php` and builds `MiniTPL\Compiler` resolves the class under both `phpscript` and `php`.

The Go tests behind this case are `TestRunGit` in `toolchain/installcmd/run_test.go` and `toolchain/updatecmd/run_test.go`, which read `references.txt`. The tests reach the remotes and are skipped unless the environment names them:

```bash
PHPScript_TEST_TOOLCHAIN=1 go test ./toolchain/...
```
