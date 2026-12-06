package gobind

import (
	"fmt"

	"github.com/titpetric/phpscript/modelutil"
)

// Namespace returns the area a script imports path as.
func Namespace(path string) string {
	area, _, ok := modelutil.GoImportArea(path)
	if !ok {
		panic(fmt.Sprintf("gobind: %q is no go package path", path))
	}
	return area
}
