package gobind_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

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

func TestSet_Bind(t *testing.T) {
	t.Parallel()
	set := gobind.For("net/http").Bind("Get", http.Get)
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	set.Register(rt)
	if !rt.FunctionExists(`Runtime\Go\Net\HTTP\Get`) {
		t.Error("Get is undefined")
	}
}

func TestSet_Type(t *testing.T) {
	t.Parallel()
	set := gobind.For("net/http").Type(http.Client{})
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	set.Register(rt)
	if _, ok := rt.LookupConstructor(`Runtime\Go\Net\HTTP\Client`); !ok {
		t.Error("the seeded type is no class")
	}
}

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
