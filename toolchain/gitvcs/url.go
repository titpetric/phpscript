package gitvcs

import (
	"strings"
)

// URL maps a repository reference to the clone URL of its host.
func URL(repo string) string {
	switch {
	case strings.HasPrefix(repo, "github.com/"):
		return "https://" + repo + ".git"
	case strings.HasPrefix(repo, "git.cdn.si/"):
		return "ssh://git@git.cdn.si:2222/" + strings.TrimPrefix(repo, "git.cdn.si/") + ".git"
	default:
		return "https://" + repo + ".git"
	}
}
