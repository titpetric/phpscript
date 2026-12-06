package gobind_test

import (
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestNamespace covers the area each path opens, including the acronyms the
// areas spell their own way.
func TestNamespace(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]string{
		"strings":       `Runtime\Go\Strings`,
		"encoding/json": `Runtime\Go\Encoding\JSON`,
		"database/sql":  `Runtime\Go\Database\SQL`,
	} {
		if got := gobind.Namespace(path); got != want {
			t.Errorf("%s opens %s, want %s", path, got, want)
		}
	}
}
