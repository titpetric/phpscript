package apidoc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

func TestDocs(t *testing.T) {
	t.Parallel()
	t.Run("index", func(t *testing.T) {
		d := &pkg.Docs{
			Classes: map[string]*pkg.SymbolDocs{"Time": {Comment: []string{"Time constructs the current instant."}}},
			Types: map[string]*pkg.TypeDocs{
				"time.Time": {Methods: map[string]*pkg.SymbolDocs{"Format": {Comment: []string{"format renders the instant."}}}},
			},
		}
		if got := d.Classes["Time"].Comment[0]; !strings.HasPrefix(got, "Time constructs") {
			t.Errorf("class comment = %q", got)
		}
		if got := d.Types["time.Time"].Methods["Format"].Comment[0]; !strings.HasPrefix(got, "format renders") {
			t.Errorf("method comment = %q", got)
		}
	})
	t.Run("symbol docs", func(t *testing.T) {
		s := pkg.SymbolDocs{Comment: []string{"get sends a GET request."}, Params: []string{"url"}}
		if len(s.Comment) != 1 || len(s.Params) != 1 {
			t.Errorf("SymbolDocs = %+v, want one comment line and one parameter", s)
		}
	})
	t.Run("type docs", func(t *testing.T) {
		d := pkg.TypeDocs{
			Fields:  map[string][]string{"ID": {"ID is the connection."}},
			Methods: map[string]*pkg.SymbolDocs{"Query": {Params: []string{"query", "args"}}},
		}
		if len(d.Fields) != 1 || len(d.Methods) != 1 {
			t.Errorf("TypeDocs = %+v, want one field and one method", d)
		}
	})
}

func TestEmbedded(t *testing.T) {
	t.Parallel()
	docs := pkg.Embedded()
	if docs == nil {
		t.Fatal("Embedded returned nil, want an index or an empty one")
	}
	if len(docs.Classes) == 0 {
		t.Fatalf("the embedded index documents no class; regenerate %s", pkg.IndexPath)
	}
	client := docs.Classes["HTTP\\Client"]
	if client == nil || len(client.Comment) == 0 {
		t.Fatalf("the embedded index documents no HTTP\\Client; regenerate %s", pkg.IndexPath)
	}
	entry := docs.Types["github.com/titpetric/phpscript/stdlib/ps.Client"]
	if entry == nil {
		t.Fatalf("the embedded index documents no member of stdlib/ps.Client")
	}
	if got := entry.Methods["Get"]; got == nil || strings.Join(got.Params, ",") != "url" {
		t.Errorf("Get parameters = %+v, want the declared name url", got)
	}
}

func TestScanDocs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	pkgDir := filepath.Join(dir, "internal", "apidoc_test")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	source := `package fake

func register(rt *Runtime) {
	rt.RegisterConstructor("Holder", newScannedHolder)
}

// newScannedHolder builds a holder.
func newScannedHolder(name string) *scannedHolder { return &scannedHolder{} }

// scannedHolder is the class under test.
type scannedHolder struct {
	// ID is the name the holder opened under.
	ID string

	hidden string
}

// Query runs a statement.
func (h *scannedHolder) Query(statement string) string { return statement }
`
	if err := os.WriteFile(filepath.Join(pkgDir, "holder.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Holder", newScannedHolder)

	docs, err := pkg.ScanDocs(rt, dir)
	if err != nil {
		t.Fatal(err)
	}

	holder := docs.Classes["Holder"]
	if holder == nil {
		t.Fatalf("the index documents no Holder: %+v", docs.Classes)
	}
	if got, want := strings.Join(holder.Params, ","), "name"; got != want {
		t.Errorf("constructor parameters = %q, want %q", got, want)
	}

	key := "github.com/titpetric/phpscript/internal/apidoc_test.scannedHolder"
	entry := docs.Types[key]
	if entry == nil {
		t.Fatalf("the index documents no member of %s: %+v", key, docs.Types)
	}
	if got, want := strings.Join(entry.Fields["ID"], " "), "ID is the name the holder opened under."; got != want {
		t.Errorf("ID documents %q, want %q", got, want)
	}
	if _, ok := entry.Fields["hidden"]; ok {
		t.Error("an unexported field reached the index, and no script can read it")
	}
	if got := entry.Methods["Query"]; got == nil || strings.Join(got.Params, ",") != "statement" {
		t.Errorf("Query = %+v, want the declared parameter name statement", got)
	}
}

func TestDocs_Apply(t *testing.T) {
	t.Parallel()
	t.Run("fills the index", func(t *testing.T) {
		classes := []pkg.Class{{
			Name:    "Holder",
			GoType:  "fake.Holder",
			Params:  []pkg.Param{{Name: "string", Type: "string"}},
			Fields:  []pkg.Field{{Name: "id", GoName: "ID", Type: "string"}},
			Methods: []pkg.Method{{Name: "query", GoName: "Query", Params: []pkg.Param{{Name: "string", Type: "string"}}}},
		}}
		d := &pkg.Docs{
			Classes: map[string]*pkg.SymbolDocs{"Holder": {Comment: []string{"Holder holds."}, Params: []string{"name"}}},
			Types: map[string]*pkg.TypeDocs{"fake.Holder": {
				Fields:  map[string][]string{"ID": {"ID is the name."}},
				Methods: map[string]*pkg.SymbolDocs{"Query": {Comment: []string{"query runs."}, Params: []string{"statement"}}},
			}},
		}
		d.Apply(classes)

		c := classes[0]
		if got, want := strings.Join(c.Comment, " "), "Holder holds."; got != want {
			t.Errorf("class comment = %q, want %q", got, want)
		}
		if got, want := c.Signature(), "public function __construct(string $name)"; got != want {
			t.Errorf("constructor = %q, want %q", got, want)
		}
		if got, want := strings.Join(c.Fields[0].Comment, " "), "ID is the name."; got != want {
			t.Errorf("property comment = %q, want %q", got, want)
		}
		if got, want := c.Methods[0].Signature(), "public function query(string $statement): "; got != want {
			t.Errorf("method = %q, want %q", got, want)
		}
	})
	t.Run("keeps reflected names on mismatch", func(t *testing.T) {
		classes := []pkg.Class{{Name: "Holder", Params: []pkg.Param{{Name: "string", Type: "string"}, {Name: "int", Type: "int"}}}}
		d := &pkg.Docs{Classes: map[string]*pkg.SymbolDocs{"Holder": {Params: []string{"name"}}}}
		d.Apply(classes)
		if got, want := classes[0].Params[0].Name, "string"; got != want {
			t.Errorf("parameter name = %q, want the reflected %q", got, want)
		}
	})
}

type scannedHolder struct {
	ID string

	hidden string
}

func (h *scannedHolder) Query(statement string) string { return statement }

func newScannedHolder(name string) *scannedHolder { return &scannedHolder{ID: name} }
