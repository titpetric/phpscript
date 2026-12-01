// Package vendor installs one reference into ext and records it in the sum.
package vendoring

import (
	"errors"
	"fmt"
	"strings"

	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/gitvcs"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

// Parse classifies an install argument as a git reference or an archive URL.
func Parse(arg string) (sumfile.Package, error) {
	if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
		return archivePackage(arg)
	}
	return gitPackage(arg)
}

// checkVCS refuses a sum entry whose vcs is neither git nor archive.
func checkVCS(pkg sumfile.Package) error {
	if pkg.VCS != sumfile.VCSGit && pkg.VCS != sumfile.VCSArchive {
		return fmt.Errorf("unknown vcs %q for %s", pkg.VCS, pkg.Reference)
	}
	return nil
}

// safeReference refuses a reference that would leave the ext directory.
func safeReference(reference string) error {
	for _, part := range strings.Split(reference, "/") {
		if part == ".." {
			return errors.New("reference escapes ext: " + reference)
		}
	}
	return nil
}

func gitPackage(arg string) (sumfile.Package, error) {
	repo, subpath, err := gitvcs.Split(arg)
	if err != nil {
		return sumfile.Package{}, err
	}
	if err := safeReference(repo + "/" + subpath); err != nil {
		return sumfile.Package{}, err
	}
	return sumfile.Package{Reference: repo, VCS: sumfile.VCSGit, VCSPath: subpath}, nil
}

func archivePackage(arg string) (sumfile.Package, error) {
	reference, err := archive.Reference(arg)
	if err != nil {
		return sumfile.Package{}, err
	}
	if err := safeReference(reference); err != nil {
		return sumfile.Package{}, err
	}
	return sumfile.Package{Reference: reference, VCS: sumfile.VCSArchive, VCSPath: arg}, nil
}
