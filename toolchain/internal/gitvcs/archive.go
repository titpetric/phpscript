package gitvcs

import (
	"bytes"
	"fmt"
	"os/exec"
)

// Archive writes the tar of commit at subpath to body, with no checkout.
func Archive(repo, commit, subpath string, body *bytes.Buffer) error {
	dir, err := CacheDir(repo)
	if err != nil {
		return err
	}
	spec := commit
	if subpath != "" && subpath != "." {
		spec = commit + ":" + subpath
	}
	cmd := exec.Command("git", "archive", "--format=tar", spec)
	cmd.Dir = dir
	cmd.Stdout = body
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git archive %s: %w: %s", spec, err, stderr.String())
	}
	return nil
}
