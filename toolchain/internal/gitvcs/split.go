// Package gitvcs clones, resolves and archives git repositories.
package gitvcs

import (
	"errors"
	"strings"
)

// Split cuts a reference into the repository and the requested sub-path.
func Split(reference string) (repo, subpath string, err error) {
	parts := strings.Split(strings.Trim(reference, "/"), "/")
	if len(parts) < 3 {
		return "", "", errors.New("reference names no host/owner/repo: " + reference)
	}
	repo = strings.Join(parts[:3], "/")
	subpath = strings.Join(parts[3:], "/")
	if subpath == "" {
		subpath = "."
	}
	return repo, subpath, nil
}
