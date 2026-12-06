package gobind

import (
	"slices"
)

// Linked reports whether path names a package this build links.
func Linked(path string) bool {
	return slices.Contains(linkedPackages(), path)
}
