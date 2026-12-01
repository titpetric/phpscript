package vendoring

import (
	"context"

	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/gitvcs"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

// Refresh re-resolves pkg and vendors a newer release, reporting whether it changed.
func Refresh(ctx context.Context, extDir string, pkg sumfile.Package) (sumfile.Package, bool, error) {
	if err := checkVCS(pkg); err != nil {
		return pkg, false, err
	}
	if pkg.VCS == sumfile.VCSArchive {
		return refreshArchive(ctx, extDir, pkg)
	}
	return refreshGit(extDir, pkg)
}

func refreshGit(extDir string, pkg sumfile.Package) (sumfile.Package, bool, error) {
	repo, _, err := gitvcs.Split(pkg.Reference)
	if err != nil {
		return pkg, false, err
	}
	subpath := pkg.VCSPath
	if err := gitvcs.Refresh(repo); err != nil {
		return pkg, false, err
	}
	ref, commit, err := gitvcs.Resolve(repo)
	if err != nil {
		return pkg, false, err
	}
	if ref == pkg.VCSRef {
		return pkg, false, nil
	}
	if err := vendorGit(extDir, repo, subpath, commit); err != nil {
		return pkg, false, err
	}
	pkg.VCSRef = ref
	return pkg, true, nil
}

func refreshArchive(ctx context.Context, extDir string, pkg sumfile.Package) (sumfile.Package, bool, error) {
	validators := validatorsFor(pkg)
	response, err := archive.Fetch(ctx, pkg.VCSPath, validators.ETag, validators.LastModified)
	if err != nil {
		return pkg, false, err
	}
	if response.NotModified {
		return pkg, false, nil
	}
	digest := archive.Digest(response.Body)
	if digest == pkg.VCSRef {
		saveArchiveCache(pkg, response)
		return pkg, false, nil
	}
	if err := vendorArchive(extDir, pkg, response.Body); err != nil {
		return pkg, false, err
	}
	saveArchiveCache(pkg, response)
	pkg.VCSRef = digest
	return pkg, true, nil
}
