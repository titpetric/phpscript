package apidoc_test

import (
	"net/http"
	"testing"
	"time"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

type fieldHolder struct {
	Bridge     *fieldBridge
	ID         string
	IsReadonly bool
	deadline   time.Time
	pool       int
}

type fieldBridge struct{}

type fieldOpaque struct {
	client  *http.Client
	timeout time.Duration
}

func newFieldHolder() *fieldHolder { return nil }

func newFieldBridge() *fieldBridge { return nil }

func newFieldOpaque() *fieldOpaque { return nil }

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

func TestReflectFields(t *testing.T) {
	t.Parallel()
	classes := reflectClasses(t)
	holder := classes["Holder"]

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

	t.Run("skips unexported", func(t *testing.T) {
		for _, f := range holder.Fields {
			if f.GoName == "deadline" || f.GoName == "pool" {
				t.Errorf("unexported field %s is published as $%s", f.GoName, f.Name)
			}
		}
	})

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

	t.Run("no struct", func(t *testing.T) {
		if got := classes[`Time\Duration`].Fields; got != nil {
			t.Errorf("a named scalar reports properties %+v, want none", got)
		}
		if got := classes["Opaque"].Fields; got != nil {
			t.Errorf("an all-unexported struct reports properties %+v, want none", got)
		}
	})

	t.Run("field type", func(t *testing.T) {
		want := map[string]string{"bridge": `Database\Bridge`, "id": "string", "is_readonly": "bool"}
		for _, f := range holder.Fields {
			if f.Type != want[f.Name] {
				t.Errorf("$%s is %s, want %s", f.Name, f.Type, want[f.Name])
			}
		}
	})
}

func TestField_Signature(t *testing.T) {
	t.Parallel()
	f := pkg.Field{Name: "is_readonly", GoName: "IsReadonly", Type: "bool"}
	if got, want := f.Signature(), "public bool $is_readonly"; got != want {
		t.Errorf("Signature() = %q, want %q", got, want)
	}
}
