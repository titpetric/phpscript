package gobind_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

// TestSet covers a set end to end on one runtime: a func binds as a function.
// A value binds as a constant. A type a signature reaches binds as a class.
func TestSet(t *testing.T) {
	t.Parallel()
	set := gobind.For("net/http").
		Bind("NewRequest", http.NewRequest).
		Bind("StatusOK", http.StatusOK)
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	set.Register(rt)
	if !rt.FunctionExists(`Runtime\Go\Net\HTTP\NewRequest`) {
		t.Error("NewRequest is undefined")
	}
	if v, ok := rt.Const(`Runtime\Go\Net\HTTP\StatusOK`); !ok || v != http.StatusOK {
		t.Errorf("StatusOK reads %v, %v", v, ok)
	}
	if _, ok := rt.LookupConstructor(`Runtime\Go\Net\HTTP\Request`); !ok {
		t.Error("the type the signature reaches is no class")
	}
}

// TestSet_Bind covers the name a binding writes and the value behind it.
func TestSet_Bind(t *testing.T) {
	t.Parallel()
	set := gobind.For("net/http").Bind("Get", http.Get)
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	set.Register(rt)
	if !rt.FunctionExists(`Runtime\Go\Net\HTTP\Get`) {
		t.Error("Get is undefined")
	}
}

// TestSet_Type covers the seed a binding files for a type no signature
// reaches: the seeded type registers as a class of the area.
func TestSet_Type(t *testing.T) {
	t.Parallel()
	set := gobind.For("net/http").Type(http.Client{})
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	set.Register(rt)
	if _, ok := rt.LookupConstructor(`Runtime\Go\Net\HTTP\Client`); !ok {
		t.Error("the seeded type is no class")
	}
}

// TestSet_Register covers a second Register on one runtime, which an import
// of the same package from two files reaches.
func TestSet_Register(t *testing.T) {
	t.Parallel()
	set := gobind.For("net/http").Bind("Get", http.Get)
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	set.Register(rt)
	set.Register(rt)
	if !rt.FunctionExists(`Runtime\Go\Net\HTTP\Get`) {
		t.Error("Get is undefined")
	}
}
