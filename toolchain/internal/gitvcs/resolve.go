package gitvcs

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/titpetric/phpscript/toolchain/internal/semver"
)

// Resolve names the newest release tag, else the head of the default branch.
func Resolve(repo string) (ref, commit string, err error) {
	dir, err := CacheDir(repo)
	if err != nil {
		return "", "", err
	}
	tags, err := output(dir, "for-each-ref", "--format=%(refname:strip=2)", "refs/tags")
	if err != nil {
		return "", "", err
	}
	if tag, ok := semver.Latest(strings.Fields(tags)); ok {
		sha, err := commitOf(dir, "refs/tags/"+tag)
		if err != nil {
			return "", "", err
		}
		return tag, sha, nil
	}
	if sha, err := commitOf(dir, "refs/heads/main"); err == nil {
		return sha, sha, nil
	}
	branch, sha, err := remoteHead(dir)
	if err != nil {
		return "", "", err
	}
	if resolved, err := commitOf(dir, "refs/heads/"+branch); err == nil {
		return resolved, resolved, nil
	}
	return sha, sha, nil
}

// parseSymref reads `git ls-remote --symref` output: the default branch and its commit.
func parseSymref(out string) (branch, sha string, err error) {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		switch {
		case len(fields) >= 3 && fields[0] == "ref:" && fields[2] == "HEAD":
			branch = strings.TrimPrefix(fields[1], "refs/heads/")
		case len(fields) >= 2 && fields[1] == "HEAD":
			sha = fields[0]
		}
	}
	if branch == "" || sha == "" {
		return "", "", fmt.Errorf("no default branch in %q", out)
	}
	return branch, sha, nil
}

func commitOf(dir, ref string) (string, error) {
	sha, err := output(dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	if sha == "" {
		return "", errors.New("no commit for " + ref)
	}
	return sha, nil
}

func remoteHead(dir string) (branch, sha string, err error) {
	out, err := output(dir, "ls-remote", "--symref", "origin", "HEAD")
	if err != nil {
		return "", "", err
	}
	return parseSymref(out)
}

func output(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
