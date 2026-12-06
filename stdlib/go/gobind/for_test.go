package gobind_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestFor covers what opens a set: a linked path answers a set and a path
// outside the linked subset is a defect the binding package hears about.
func TestFor(t *testing.T) {
	t.Parallel()
	if set := gobind.For("net/http"); set == nil {
		t.Error("net/http opened no set")
	}
	for _, path := range []string{"net/rpc", "github.com/titpetric/gozero"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s opened a set", path)
				}
			}()
			gobind.For(path)
		}()
	}
}
