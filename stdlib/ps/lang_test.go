package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func TestGetType(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
echo gettype(1), "|", gettype(1.5), "|", gettype("a"), "|", gettype(true), "|",
	gettype(null), "|", gettype([]), "|", gettype(new stdClass);`)

	if want := "integer|double|string|boolean|NULL|array|object"; got != want {
		t.Errorf("gettype = %q, want %q", got, want)
	}
}

func TestIntval(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
echo intval("42abc"), "|", intval("abc"), "|", intval("  12  "), "|", intval("1e3"), "|",
	intval(true), "|", intval(null), "|", intval(12.9), "|", intval(12.9, 16), "|",
	intval([]), "|", intval([1, 2]), "|", intval(["k" => "v"]);`)

	if want := "42|0|12|1000|1|0|12|12|0|1|1"; got != want {
		t.Errorf("intval = %q, want %q", got, want)
	}
}

func TestIntvalBase(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
echo intval("0x1A", 16), "|", intval("0x1A", 0), "|", intval("  -0x10", 0), "|",
	intval("0b101", 0), "|", intval("012", 0), "|", intval("12", 0), "|", intval("0", 0), "|",
	intval("0o12", 8), "|", intval("zz", 36), "|", intval("+42", 10), "|",
	intval("", 16), "|", intval("0x", 16), "|", intval("12", 1), "|", intval("12", 37);`)

	if want := "26|26|-16|5|10|12|0|0|1295|42|0|0|0|0"; got != want {
		t.Errorf("intval with a base = %q, want %q", got, want)
	}
}

func TestIntvalSaturates(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
echo intval("9223372036854775807", 10), "|", intval("9223372036854775808", 10), "|",
	intval("-9223372036854775808", 10), "|", intval("99999999999999999999", 10);`)

	if want := "9223372036854775807|9223372036854775807|-9223372036854775808|9223372036854775807"; got != want {
		t.Errorf("intval at the bounds = %q, want %q", got, want)
	}
}

func TestCallUserFuncArray(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
function join3($a, $b, $c) { return $a . $b . $c; }
echo call_user_func_array("join3", ["x", "y", "z"]);
echo "|";
echo call_user_func_array(function (...$args) { return count($args); }, [1, 2, 3, 4]);
echo "|";
echo call_user_func_array(function () { return "none"; }, []);`)

	if want := "xyz|4|none"; got != want {
		t.Errorf("call_user_func_array = %q, want %q", got, want)
	}
}

func TestGetTypeSeparatesAnArrayFromAStruct(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.RegisterConstructor("Holder", func() any { return &holder{Name: "held"} })

	program, err := rt.Load(`<?php
$arr = [1, 2];
$obj = new Holder;
echo gettype($arr), "|", gettype($obj), "|", gettype($obj->name), "|", $obj->name;`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}

	if want := "array|object|string|held"; out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

type holder struct {
	Name string
}
