// Package sumfile reads and writes phpscript.sum.
package sumfile

// VCSGit names a package vendored from a git repository.
const VCSGit = "git"

// VCSArchive names a package vendored from an HTTP archive.
const VCSArchive = "archive"

// Package is one vendored package in phpscript.sum.
type Package struct {
	Reference string `yaml:"reference"`
	VCS       string `yaml:"vcs"`
	VCSPath   string `yaml:"vcs_path"`
	VCSRef    string `yaml:"vcs_ref"`
}

// Key names the package by its reference and requested path.
func (p Package) Key() string {
	return p.Reference + "\x00" + p.VCSPath
}
