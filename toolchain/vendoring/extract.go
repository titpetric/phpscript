package vendoring

import (
	"os"
	"path/filepath"

	"github.com/titpetric/phpscript/toolchain/internal/archive"
	"github.com/titpetric/phpscript/toolchain/internal/sumfile"
)

// Dest is where a package's files land below extDir.
func Dest(extDir string, pkg sumfile.Package) string {
	base := filepath.Join(extDir, filepath.FromSlash(pkg.Reference))
	if pkg.VCS == sumfile.VCSGit && pkg.VCSPath != "." {
		return filepath.Join(base, filepath.FromSlash(pkg.VCSPath))
	}
	return base
}

func reset(dst string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return os.MkdirAll(dst, 0o755)
}

func validatorsFor(pkg sumfile.Package) archive.Meta {
	_, metaPath, err := archive.CachePaths(pkg.Reference)
	if err != nil {
		return archive.Meta{}
	}
	meta, _ := archive.LoadMeta(metaPath)
	return meta
}

func cachedBody(pkg sumfile.Package) ([]byte, bool) {
	bodyPath, _, err := archive.CachePaths(pkg.Reference)
	if err != nil {
		return nil, false
	}
	return archive.LoadBody(bodyPath)
}

func saveArchiveCache(pkg sumfile.Package, response *archive.Response) {
	bodyPath, metaPath, err := archive.CachePaths(pkg.Reference)
	if err != nil {
		return
	}
	_ = archive.SaveBody(bodyPath, response.Body)
	_ = archive.SaveMeta(metaPath, archive.Meta{
		ETag:         response.ETag,
		LastModified: response.LastModified,
	})
}
