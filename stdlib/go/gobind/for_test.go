package gobind_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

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
