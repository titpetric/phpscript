package gobind

import (
	"fmt"
)

// For opens the set of a linked go import path.
func For(path string) *Set {
	if !Linked(path) {
		panic(fmt.Sprintf("gobind: %q is outside the linked standard library", path))
	}
	return &Set{path: path, area: Namespace(path)}
}
