package apidoc_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
)

// TestCitation covers every spelling one citation answers in: the qualified Go
// symbol a description cites, the selector source writes, the markdown link, and
// the name an implements clause prints.
func TestCitation(t *testing.T) {
	t.Parallel()
	t.Run("spellings", func(t *testing.T) {
		c := pkg.Citation{
			Package: "net/http",
			Name:    "Client",
			Go:      "http.Client",
			URL:     "https://pkg.go.dev/net/http#Client",
		}
		if got, want := c.Symbol(), "net/http.Client"; got != want {
			t.Errorf("Symbol() = %q, want %q", got, want)
		}
		if got, want := c.Short(), "http.Client"; got != want {
			t.Errorf("Short() = %q, want %q", got, want)
		}
		if got, want := c.Link(), "[net/http.Client](https://pkg.go.dev/net/http#Client)"; got != want {
			t.Errorf("Link() = %q, want %q", got, want)
		}
		if got, want := c.Clause(), "http.Client"; got != want {
			t.Errorf("Clause() = %q, want %q", got, want)
		}
	})
	// A builtin has no import path.
	t.Run("symbol", func(t *testing.T) {
		if got, want := (pkg.Citation{Name: "error"}).Symbol(), "error"; got != want {
			t.Errorf("Symbol() = %q, want %q", got, want)
		}
	})
	// The selector Go source writes is not the last element of the import
	// path: encoding/json/v2 declares json.Marshaler. A citation that guessed
	// from the path would read v2.Marshaler.
	t.Run("short", func(t *testing.T) {
		c := pkg.Citation{Package: "encoding/json/v2", Name: "Marshaler", Go: "json.Marshaler"}
		if got := c.Short(); got != "json.Marshaler" {
			t.Errorf("Short() = %q, want %q", got, "json.Marshaler")
		}
		if got, want := (pkg.Citation{Name: "error"}).Short(), "error"; got != want {
			t.Errorf("Short() with no selector = %q, want %q", got, want)
		}
	})
	// A standard library symbol links its reference page. The listing names all
	// other symbols bare, because no page exists to point a reader at.
	t.Run("link", func(t *testing.T) {
		module := pkg.Citation{Package: "github.com/titpetric/phpscript/runner", Name: "Throwable", Go: "runner.Throwable"}
		if got, want := module.Link(), "github.com/titpetric/phpscript/runner.Throwable"; got != want {
			t.Errorf("Link() = %q, want the bare symbol %q", got, want)
		}
	})
	// The name an implements clause prints: the PHP spelling where a script
	// can type it; the Go selector otherwise.
	t.Run("clause", func(t *testing.T) {
		c := pkg.Citation{Package: "x", Name: "Throwable", Go: "x.Throwable", PHP: "Throwable"}
		if got, want := c.Clause(), "Throwable"; got != want {
			t.Errorf("Clause() = %q, want %q", got, want)
		}
	})
}
