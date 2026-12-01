package gitvcs

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Refresh clones a repository on first use and fetches every branch and tag after that.
func Refresh(repo string) (string, error) {
	dir, err := CacheDir(repo)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, "HEAD")); err != nil {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return "", err
		}
		if err := git("", "clone", "--bare", "--quiet", URL(repo), dir); err != nil {
			return "", err
		}
		return dir, nil
	}
	if err := git(dir, "fetch", "--quiet", "--force", "--tags", "origin", "+refs/heads/*:refs/heads/*"); err != nil {
		return "", err
	}
	return dir, nil
}

func git(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w: %s", args, err, out)
	}
	return nil
}
