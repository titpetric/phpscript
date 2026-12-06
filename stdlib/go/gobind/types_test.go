package gobind_test

import (
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestSet_Types covers the walk over the bound signatures: the package's types
// return the names they declare. A type another package declares stays out. A
// set that binds no function reaches nothing.
func TestSet_Types(t *testing.T) {
	t.Parallel()
	types := gobind.For("net/http").
		Bind("NewRequest", http.NewRequest).
		Bind("Get", http.Get).
		Types()
	// NewRequest returns *http.Request, whose fields reach the rest.
	for _, name := range []string{"Request", "Response", "Header", "Cookie"} {
		if _, ok := types[name]; !ok {
			t.Errorf("%s is not among the types the signatures reach: %v", name, names(types))
		}
	}
	// url.URL is a field of http.Request, and url declares it. It reaches a
	// script through the field and under no name of this area.
	if _, ok := types["URL"]; ok {
		t.Error("a type of another package took a name of this area")
	}
	if got := gobind.For("net/http").Bind("StatusOK", http.StatusOK).Types(); len(got) != 0 {
		t.Errorf("a constant reached the types %v", names(got))
	}
}

// names lists the keys of a type map, for a failure that reads.
func names[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for name := range m {
		out = append(out, name)
	}
	return out
}
