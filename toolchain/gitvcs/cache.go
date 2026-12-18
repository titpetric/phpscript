package gitvcs

import (
	"os"
	"path/filepath"
)

// CacheDir is the bare checkout of a repository in the user cache.
func CacheDir(repo string) (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "phpscript", "vcs", filepath.FromSlash(repo)), nil
}
