package gobind_test

import (
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func TestEntry(t *testing.T) {
	t.Parallel()
	entry := gobind.Entry{Name: "NewRequest", Value: http.NewRequest}
	if entry.Name != "NewRequest" || entry.Value == nil {
		t.Errorf("the entry is %v", entry)
	}
}
