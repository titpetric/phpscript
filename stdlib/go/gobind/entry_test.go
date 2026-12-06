package gobind_test

import (
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestEntry covers the pair a binding writes: the name go spells and the value
// behind it.
func TestEntry(t *testing.T) {
	t.Parallel()
	entry := gobind.Entry{Name: "NewRequest", Value: http.NewRequest}
	if entry.Name != "NewRequest" || entry.Value == nil {
		t.Errorf("the entry is %v", entry)
	}
}
