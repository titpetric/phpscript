package apidoc_test

import (
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
)

// phpClass is a class holding every element a definition prints: a
// description, a cited standard library symbol, a satisfied interface, a
// documented property, an undocumented property, plus a method.
func phpClass() pkg.Class {
	return pkg.Class{
		Name:    "Database",
		Comment: []string{"Database is the database client scripts query."},
		Params:  []pkg.Param{{Name: "name", Type: "string"}},
		Binds:   "github.com/titpetric/phpscript/stdlib/ps/database",
		Uses:    pkg.Citation{Package: "github.com/titpetric/phpscript/stdlib/ps/database", Name: "Database", Go: "database.Database"},
		Implements: []pkg.Citation{
			{Package: "fmt", Name: "Stringer", Go: "fmt.Stringer", URL: "https://pkg.go.dev/fmt#Stringer"},
		},
		Fields: []pkg.Field{
			{Name: "id", GoName: "ID", Type: "string"},
			{
				Name:    "is_readonly",
				GoName:  "IsReadonly",
				Type:    "bool",
				Comment: []string{"IsReadonly restricts the client to statements that only read.", "", "PHP reads and writes it as `$db->is_readonly`."},
			},
		},
		Methods: []pkg.Method{
			{
				Name:    "get_all",
				GoName:  "GetAll",
				Params:  []pkg.Param{{Name: "query", Type: "string"}, {Name: "args", Type: "mixed", Variadic: true}},
				Returns: "mixed",
				Comment: []string{"get_all returns all result rows."},
			},
		},
	}
}

// TestClass_PHP covers the definition a class prints: the fields before the
// functions, every member's godoc as a docblock. No body appears anywhere.
func TestClass_PHP(t *testing.T) {
	t.Parallel()
	t.Run("definition", func(t *testing.T) {
		want := `/**
 * Database is the database client scripts query.
 *
 * Binds github.com/titpetric/phpscript/stdlib/ps/database package, uses Database.
 * Implements [fmt.Stringer](https://pkg.go.dev/fmt#Stringer).
 */
class Database implements fmt.Stringer
{
    public string $id;

    /**
     * IsReadonly restricts the client to statements that only read.
     *
     * PHP reads and writes it as ` + "`$db->is_readonly`" + `.
     */
    public bool $is_readonly;

    public function __construct(string $name);

    /**
     * get_all returns all result rows.
     */
    public function get_all(string $query, mixed ...$args): mixed;
}
`
		if got := phpClass().PHP(); got != want {
			t.Errorf("PHP() =\n%s\nwant\n%s", got, want)
		}
	})
	// The order of the two halves: a reader looking for a class's data reads it
	// before the behaviour, which is the order `go doc` prints a Go type in.
	t.Run("fields before functions", func(t *testing.T) {
		out := phpClass().PHP()
		property := strings.Index(out, "public bool $is_readonly;")
		constructor := strings.Index(out, "public function __construct")
		method := strings.Index(out, "public function get_all")
		switch {
		case property < 0 || constructor < 0 || method < 0:
			t.Fatalf("a member is missing from the definition:\n%s", out)
		case property > constructor:
			t.Error("a property prints after the constructor, want every property first")
		case constructor > method:
			t.Error("the constructor prints after a method, want it first of the functions")
		}
	})
	// Where a declaration ends: the implementation is Go, not PHP a reader
	// could open. A declaration ends at the semicolon; no body invites a reader
	// to look inside.
	t.Run("no body", func(t *testing.T) {
		for _, line := range strings.Split(phpClass().PHP(), "\n") {
			trimmed := strings.TrimSpace(line)
			if !strings.HasPrefix(trimmed, "public ") {
				continue
			}
			if !strings.HasSuffix(trimmed, ";") {
				t.Errorf("declaration does not end with a semicolon: %q", trimmed)
			}
			if strings.Contains(trimmed, "{") {
				t.Errorf("declaration carries a body: %q", trimmed)
			}
		}
	})
}

// TestClassPHPWithoutMembers covers a class lacking any property to print: it
// prints no property section or prose about the absence. HTTP\Client is the
// only such class in this tree. A sentence saying it holds nothing is a
// sentence about the binding, not about the class.
func TestClassPHPWithoutMembers(t *testing.T) {
	t.Parallel()
	c := pkg.Class{
		Name:    "HTTP\\Client",
		Comment: []string{"HTTP\\Client sends requests."},
		Binds:   "github.com/titpetric/phpscript/stdlib/ps/http",
		Uses:    pkg.Citation{Package: "net/http", Name: "Client", Go: "http.Client", URL: "https://pkg.go.dev/net/http#Client"},
		Params:  []pkg.Param{{Name: "options", Type: "mixed"}},
	}
	want := `/**
 * HTTP\Client sends requests.
 *
 * Binds github.com/titpetric/phpscript/stdlib/ps/http package, uses [net/http.Client](https://pkg.go.dev/net/http#Client).
 */
class HTTP\Client
{
    public function __construct(mixed $options);
}
`
	if got := c.PHP(); got != want {
		t.Errorf("PHP() =\n%s\nwant\n%s", got, want)
	}
}

// TestClass_Describe covers the description: the godoc of the bound Go type,
// then the citation of that type and the interfaces it satisfies. The
// renderer adds no further line.
func TestClass_Describe(t *testing.T) {
	t.Parallel()
	t.Run("with godoc", func(t *testing.T) {
		got := phpClass().Describe()
		want := []string{
			"Database is the database client scripts query.",
			"",
			"Binds github.com/titpetric/phpscript/stdlib/ps/database package, uses Database.",
			"Implements [fmt.Stringer](https://pkg.go.dev/fmt#Stringer).",
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("Describe() = %q, want %q", got, want)
		}
	})
	// A class the index holds no comment for prints the citation alone; the
	// renderer invents no sentence around it.
	t.Run("without godoc", func(t *testing.T) {
		c := pkg.Class{Name: "RuntimeException", Binds: "x", Uses: pkg.Citation{Package: "x", Name: "Exception", Go: "x.Exception"}}
		got := c.Describe()
		if len(got) != 1 || got[0] != "Binds x package, uses Exception." {
			t.Errorf("Describe() = %q, want the citation alone", got)
		}
	})
}

// TestClass_Rename covers the copy an alias prints: the SPL exception
// names share one constructor, one entry; a caller asking about
// RuntimeException reads that name in the header.
func TestClass_Rename(t *testing.T) {
	t.Parallel()
	c := pkg.Class{Name: "Error", Aliases: []string{"RuntimeException", "TypeError"}}
	renamed := c.Rename("RuntimeException")
	if got, want := renamed.Name, "RuntimeException"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
	if renamed.Aliases != nil {
		t.Errorf("Aliases = %q, want none: the name asked about is not its own alias", renamed.Aliases)
	}
	if got, want := c.Name, "Error"; got != want {
		t.Errorf("the original class is now named %q, want %q", got, want)
	}
}
