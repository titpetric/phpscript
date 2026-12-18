package ps_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func TestGetClass(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Site {}
$s = new Site;
var_dump(get_class($s), get_class(null));`)

	want := "string(4) \"Site\"\nbool(false)\n"
	if got != want {
		t.Errorf("get_class = %q, want %q", got, want)
	}
}

func TestGetClassOfABindingError(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.RegisterFunc("boom", func() (any, error) { return nil, errors.New("boom") })

	program, err := rt.Load(`<?php try { boom(); } catch (Exception $e) { echo get_class($e); }`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	if want := "Exception"; out.String() != want {
		t.Errorf("get_class of a binding error = %q, want %q", out.String(), want)
	}
}

func TestGetClassOfAHostValue(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.RegisterConstructor("Holder", func() any { return &holder{Name: "held"} })

	program, err := rt.Load(`<?php $h = new Holder; echo get_class($h);`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	if want := "holder"; out.String() != want {
		t.Errorf("get_class of a host value = %q, want the Go type name %q", out.String(), want)
	}
}

func TestNoParentClass(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Site {}
$s = new Site;
var_dump(get_parent_class($s), is_subclass_of($s, "Site"), get_class($s) === "Site");`)

	want := "bool(false)\nbool(false)\nbool(true)\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestGetObjectVars(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Site { public $greeting = "hei"; }
$s = new Site;
$s->added = 1;
var_dump(get_object_vars($s));
var_dump(get_object_vars((object) array("a", "b")));
var_dump(get_object_vars("Site"), get_object_vars(42));`)

	want := "array(2) {\n" +
		"  [\"greeting\"]=>\n" +
		"  string(3) \"hei\"\n" +
		"  [\"added\"]=>\n" +
		"  int(1)\n" +
		"}\n" +
		"array(2) {\n" +
		"  [0]=>\n" +
		"  string(1) \"a\"\n" +
		"  [1]=>\n" +
		"  string(1) \"b\"\n" +
		"}\n" +
		"array(0) {\n}\n" +
		"array(0) {\n}\n"
	if got != want {
		t.Errorf("get_object_vars =\n%s\nwant:\n%s", got, want)
	}
}

func TestMethodExists(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Site { public function hello() { return "hi"; } }
$s = new Site;
var_dump(method_exists($s, "hello"), method_exists($s, "HELLO"), method_exists($s, "nope"));
var_dump(method_exists("Site", "hello"), method_exists("Nope", "hello"));`)

	want := "bool(true)\nbool(true)\nbool(false)\nbool(true)\nbool(false)\n"
	if got != want {
		t.Errorf("method_exists = %q, want %q", got, want)
	}
}

func TestPropertyExists(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Site { public $greeting = "hei"; }
$s = new Site;
$s->added = 1;
var_dump(property_exists($s, "greeting"), property_exists($s, "added"), property_exists($s, "nope"));
var_dump(property_exists("Site", "greeting"));`)

	want := "bool(true)\nbool(true)\nbool(false)\nbool(false)\n"
	if got != want {
		t.Errorf("property_exists = %q, want %q", got, want)
	}
}

func TestSPLObjectIdentity(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Site {}
$a = new Site;
$b = new Site;
var_dump(spl_object_id($a) === spl_object_id($a));
var_dump(spl_object_id($a) === spl_object_id($b));
var_dump(spl_object_hash($a) === spl_object_hash($a));
var_dump(spl_object_hash($a) === spl_object_hash($b));
var_dump(strlen(spl_object_hash($a)));`)

	want := "bool(true)\nbool(false)\nbool(true)\nbool(false)\nint(32)\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
