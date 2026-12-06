package apidoc_test

import (
	"net/http"
	"testing"
	"time"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

// fieldHolder is the shape a binding with readable properties takes: exported
// fields a script reads, machinery it does not read, plus a field holding a
// registered class.
type fieldHolder struct {
	Bridge     *fieldBridge
	ID         string
	IsReadonly bool
	deadline   time.Time
	pool       int
}

type fieldBridge struct{}

// fieldOpaque is the shape HTTP\Client's bound type takes: it holds a
// standard library client, plus a timeout, publishing neither.
type fieldOpaque struct {
	client  *http.Client
	timeout time.Duration
}

func newFieldHolder() *fieldHolder { return nil }

func newFieldBridge() *fieldBridge { return nil }

func newFieldOpaque() *fieldOpaque { return nil }

// reflectClasses reflects the test classes, keyed by the PHP name.
func reflectClasses(t *testing.T) map[string]pkg.Class {
	t.Helper()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Holder", newFieldHolder)
	rt.RegisterConstructor(`Database\Bridge`, newFieldBridge)
	rt.RegisterConstructor(`Time\Duration`, func() time.Duration { return 0 })
	rt.RegisterConstructor("Opaque", newFieldOpaque)
	_, classes := pkg.Reflect(rt)
	byName := map[string]pkg.Class{}
	for _, c := range classes {
		byName[c.Name] = c
	}
	return byName
}

// TestReflectFields covers the properties a class publishes: the two spellings
// a property holds, the unexported fields that reach no listing, the order the
// struct declares them in, and the type a property read answers with.
func TestReflectFields(t *testing.T) {
	t.Parallel()
	classes := reflectClasses(t)
	holder := classes["Holder"]

	// The Go field name keys the doc index, and the snake_case name is what a
	// script writes.
	t.Run("spellings", func(t *testing.T) {
		if len(holder.Fields) == 0 {
			t.Fatal("reflect found no property")
		}
		if got, want := holder.Fields[1].GoName, "ID"; got != want {
			t.Errorf("GoName = %q, want %q", got, want)
		}
		if got, want := holder.Fields[1].Name, "id"; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
	})

	// Runtime.structField resolves a property read to an exported field and
	// reports an unexported field as absent; a listing naming an unexported
	// property would name something no script can read.
	t.Run("skips unexported", func(t *testing.T) {
		for _, f := range holder.Fields {
			if f.GoName == "deadline" || f.GoName == "pool" {
				t.Errorf("unexported field %s is published as $%s", f.GoName, f.Name)
			}
		}
	})

	// The order properties print in: the order the struct declares them; `go
	// doc` prints a struct in the same order.
	t.Run("declaration order", func(t *testing.T) {
		want := []string{"bridge", "id", "is_readonly"}
		if len(holder.Fields) != len(want) {
			t.Fatalf("reflect returned %d properties, want %d: %+v", len(holder.Fields), len(want), holder.Fields)
		}
		for i, name := range want {
			if holder.Fields[i].Name != name {
				t.Errorf("property %d = $%s, want $%s", i, holder.Fields[i].Name, name)
			}
		}
	})

	// The types that publish no property: a named scalar a constructor returns,
	// which Time\Duration is, plus a struct declaring every field unexported,
	// which HTTP\Client's bound type does.
	t.Run("no struct", func(t *testing.T) {
		if got := classes[`Time\Duration`].Fields; got != nil {
			t.Errorf("a named scalar reports properties %+v, want none", got)
		}
		if got := classes["Opaque"].Fields; got != nil {
			t.Errorf("an all-unexported struct reports properties %+v, want none", got)
		}
	})

	// A field holding a registered class reports that class, as a return value
	// does. A field of any other kind maps through the PHP spelling of its Go
	// kind.
	t.Run("field type", func(t *testing.T) {
		want := map[string]string{"bridge": `Database\Bridge`, "id": "string", "is_readonly": "bool"}
		for _, f := range holder.Fields {
			if f.Type != want[f.Name] {
				t.Errorf("$%s is %s, want %s", f.Name, f.Type, want[f.Name])
			}
		}
	})
}

// TestField_Signature covers the property declaration a definition prints.
func TestField_Signature(t *testing.T) {
	t.Parallel()
	f := pkg.Field{Name: "is_readonly", GoName: "IsReadonly", Type: "bool"}
	if got, want := f.Signature(), "public bool $is_readonly"; got != want {
		t.Errorf("Signature() = %q, want %q", got, want)
	}
}
