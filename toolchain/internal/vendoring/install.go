package vendoring

import (
	"bytes"
	"context"
	"fmt"

	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/gitvcs"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

// Install resolves the newest release of arg and vendors it below extDir.
func Install(ctx context.Context, extDir, arg string) (sumfile.Package, error) {
	pkg, err := Parse(arg)
	if err != nil {
		return sumfile.Package{}, err
	}
	if pkg.VCS == sumfile.VCSArchive {
		return installArchive(ctx, extDir, pkg)
	}
	return installGit(extDir, pkg)
}

func installGit(extDir string, pkg sumfile.Package) (sumfile.Package, error) {
	repo, _, err := gitvcs.Split(pkg.Reference)
	if err != nil {
		return pkg, err
	}
	subpath := pkg.VCSPath
	if err := gitvcs.Refresh(repo); err != nil {
		return pkg, err
	}
	ref, commit, err := gitvcs.Resolve(repo)
	if err != nil {
		return pkg, err
	}
	if err := vendorGit(extDir, repo, subpath, commit); err != nil {
		return pkg, err
	}
	pkg.VCSRef = ref
	return pkg, nil
}

func vendorGit(extDir, repo, subpath, commit string) error {
	dst := Dest(extDir, sumfile.Package{Reference: repo, VCS: sumfile.VCSGit, VCSPath: subpath})
	if err := reset(dst); err != nil {
		return err
	}
	var body bytes.Buffer
	if err := gitvcs.Archive(repo, commit, subpath, &body); err != nil {
		return err
	}
	return archive.ExtractFlat(body.Bytes(), dst)
}

func installArchive(ctx context.Context, extDir string, pkg sumfile.Package) (sumfile.Package, error) {
	validators := validatorsFor(pkg)
	response, err := archive.Fetch(ctx, pkg.VCSPath, validators.ETag, validators.LastModified)
	if err != nil {
		return pkg, err
	}
	body := response.Body
	if response.NotModified {
		cached, ok := cachedBody(pkg)
		if !ok {
			return pkg, fmt.Errorf("archive answered not modified and no cached body exists: %s", pkg.VCSPath)
		}
		body = cached
	}
	pkg.VCSRef = archive.Digest(body)
	if err := vendorArchive(extDir, pkg, body); err != nil {
		return pkg, err
	}
	if !response.NotModified {
		saveArchiveCache(pkg, response)
	}
	return pkg, nil
}

func vendorArchive(extDir string, pkg sumfile.Package, body []byte) error {
	dst := Dest(extDir, pkg)
	if err := reset(dst); err != nil {
		return err
	}
	return archive.Extract(body, dst)
}
