package apidoc_test

import (
	"net/http"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

type implementsErrorType struct{}

func (implementsErrorType) Error() string { return "" }

type implementsThrowableType struct{}

func (implementsThrowableType) Error() string { return "" }

func (implementsThrowableType) ThrowableClass() string { return "RuntimeException" }

type implementsStringerType struct{}

func (implementsStringerType) String() string { return "" }

type implementsBothType struct{}

func (implementsBothType) Error() string  { return "" }
func (implementsBothType) String() string { return "" }

type implementsReaderType struct{}

func (implementsReaderType) Read([]byte) (int, error) { return 0, nil }

type implementsHandlerType struct{}

func (implementsHandlerType) ServeHTTP(http.ResponseWriter, *http.Request) {}

type implementsPlainType struct{}

func newImplementsErrorType() implementsErrorType         { return implementsErrorType{} }
func newImplementsThrowableType() implementsThrowableType { return implementsThrowableType{} }
func newImplementsStringerType() implementsStringerType   { return implementsStringerType{} }
func newImplementsBothType() implementsBothType           { return implementsBothType{} }
func newImplementsReaderType() implementsReaderType       { return implementsReaderType{} }
func newImplementsHandlerType() implementsHandlerType     { return implementsHandlerType{} }
func newImplementsPlainType() implementsPlainType         { return implementsPlainType{} }

func implementsClasses(t *testing.T) map[string]pkg.Class {
	t.Helper()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Err", newImplementsErrorType)
	rt.RegisterConstructor("Throw", newImplementsThrowableType)
	rt.RegisterConstructor("Stringer", newImplementsStringerType)
	rt.RegisterConstructor("Both", newImplementsBothType)
	rt.RegisterConstructor("Reader", newImplementsReaderType)
	rt.RegisterConstructor("Handler", newImplementsHandlerType)
	rt.RegisterConstructor("Plain", newImplementsPlainType)
	_, classes := pkg.Reflect(rt)
	byName := map[string]pkg.Class{}
	for _, c := range classes {
		byName[c.Name] = c
	}
	return byName
}

func TestReflectImplementsBuiltinError(t *testing.T) {
	t.Parallel()
	got := implementsClasses(t)["Err"].Implements
	if len(got) != 1 {
		t.Fatalf("Implements = %+v, want the error interface alone", got)
	}
	if got[0].Clause() != "error" {
		t.Errorf("Clause() = %q, want %q", got[0].Clause(), "error")
	}
	if want := "https://pkg.go.dev/builtin#error"; got[0].URL != want {
		t.Errorf("URL = %q, want %q", got[0].URL, want)
	}
}

func TestReflectImplementsThrowableCoversError(t *testing.T) {
	t.Parallel()
	got := implementsClasses(t)["Throw"].Implements
	if len(got) != 1 {
		t.Fatalf("Implements = %+v, want Throwable alone", got)
	}
	if got[0].Clause() != "Throwable" {
		t.Errorf("Clause() = %q, want %q", got[0].Clause(), "Throwable")
	}
	if got[0].PHP != "Throwable" {
		t.Errorf("PHP = %q, want %q", got[0].PHP, "Throwable")
	}
	if got[0].Clause() == "error" {
		t.Error("error is cited beside Throwable, want the covered interface dropped")
	}
}

func TestReflectImplementsStringer(t *testing.T) {
	t.Parallel()
	got := implementsClasses(t)["Stringer"].Implements
	if len(got) != 1 || got[0].Clause() != "fmt.Stringer" {
		t.Errorf("Implements = %+v, want fmt.Stringer alone", got)
	}
}

func TestReflectImplementsSortsClauses(t *testing.T) {
	t.Parallel()
	got := implementsClasses(t)["Both"].Implements
	if len(got) != 2 {
		t.Fatalf("Implements = %+v, want error and fmt.Stringer", got)
	}
	if got[0].Clause() != "error" || got[1].Clause() != "fmt.Stringer" {
		t.Errorf("clauses = %q, %q, want sorted error then fmt.Stringer", got[0].Clause(), got[1].Clause())
	}
}

func TestReflectImplementsStdlibInterfaces(t *testing.T) {
	t.Parallel()
	classes := implementsClasses(t)
	if got := classes["Reader"].Implements; len(got) != 1 || got[0].Clause() != "io.Reader" {
		t.Errorf("Reader Implements = %+v, want io.Reader alone", got)
	}
	if got := classes["Handler"].Implements; len(got) != 1 || got[0].Clause() != "http.Handler" {
		t.Errorf("Handler Implements = %+v, want http.Handler alone", got)
	}
}

func TestReflectImplementsPlainType(t *testing.T) {
	t.Parallel()
	if got := implementsClasses(t)["Plain"].Implements; len(got) != 0 {
		t.Errorf("Implements = %+v, want none", got)
	}
}
