package apidoc_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

type bindsEmbedded struct {
	time.Time
	Name string
}

type bindsResponse struct {
	Response *http.Response
	Code     int
}

type bindsUnrelated struct {
	Client *http.Client
}

func newBindsEmbedded() *bindsEmbedded   { return nil }
func newBindsResponse() *bindsResponse   { return nil }
func newBindsUnrelated() *bindsUnrelated { return nil }
func newBindsInstant() time.Time         { return time.Time{} }

func classByName(t *testing.T, classes []pkg.Class, name string) pkg.Class {
	t.Helper()
	for _, c := range classes {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("class %s not reflected: %+v", name, classes)
	return pkg.Class{}
}

func TestReflectBindsEmbeddedStdlib(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Embedded", newBindsEmbedded)

	_, classes := pkg.Reflect(rt)
	c := classByName(t, classes, "Embedded")

	if got, want := c.Uses.Package, "time"; got != want {
		t.Errorf("Uses.Package = %q, want %q", got, want)
	}
	if got, want := c.Uses.Name, "Time"; got != want {
		t.Errorf("Uses.Name = %q, want %q", got, want)
	}
	if c.Uses.URL == "" {
		t.Error("Uses.URL is empty, want the standard library reference page")
	}
}

func TestReflectBindsRelatedFieldName(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Related", newBindsResponse)

	_, classes := pkg.Reflect(rt)
	c := classByName(t, classes, "Related")

	if got, want := c.Uses.Symbol(), "net/http.Response"; got != want {
		t.Errorf("Uses.Symbol() = %q, want %q", got, want)
	}
	if got, want := c.Binds, "github.com/titpetric/phpscript/internal/apidoc_test"; got != want {
		t.Errorf("Binds = %q, want %q", got, want)
	}
}

func TestReflectBindsUnrelatedFieldKeepsWrapper(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Unrelated", newBindsUnrelated)

	_, classes := pkg.Reflect(rt)
	c := classByName(t, classes, "Unrelated")

	if got, want := c.Uses.Name, "bindsUnrelated"; got != want {
		t.Errorf("Uses.Name = %q, want the wrapper %q", got, want)
	}
	if c.Uses.URL != "" {
		t.Errorf("Uses.URL = %q, want none for a module type", c.Uses.URL)
	}
	if !strings.HasSuffix(c.GoType, ".bindsUnrelated") || strings.Contains(c.GoType, "*") {
		t.Errorf("GoType = %q, want the dereferenced key", c.GoType)
	}
}

func TestReflectBindsStdlibTypeDirectly(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Instant", newBindsInstant)

	_, classes := pkg.Reflect(rt)
	c := classByName(t, classes, "Instant")

	if got, want := c.Uses.Symbol(), "time.Time"; got != want {
		t.Errorf("Uses.Symbol() = %q, want %q", got, want)
	}
	if c.Uses.URL == "" {
		t.Error("Uses.URL is empty, want the standard library reference page")
	}
}

func TestReflectBindsUnnamedType(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Anonymous", func() struct{ Number int } { return struct{ Number int }{} })

	_, classes := pkg.Reflect(rt)
	c := classByName(t, classes, "Anonymous")

	if c.GoType != "" {
		t.Errorf("GoType = %q, want none for an unnamed type", c.GoType)
	}
	if c.Uses.Name != "" || c.Uses.Package != "" {
		t.Errorf("Uses = %+v, want none for an unnamed type", c.Uses)
	}
}
