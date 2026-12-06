package gobind_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestLinkedPackages covers the list itself: sorted for reading, free of the
// trees no binding reaches, a copy the caller cannot write through.
func TestLinkedPackages(t *testing.T) {
	t.Parallel()
	list := gobind.LinkedPackages()
	if !slices.IsSorted(list) {
		t.Error("the list is not sorted")
	}
	for _, path := range list {
		if strings.Contains(path, "internal") {
			t.Errorf("%s is an internal tree", path)
		}
	}
	list[0] = "written"
	if gobind.LinkedPackages()[0] == "written" {
		t.Error("the list is the caller's to write")
	}
}
