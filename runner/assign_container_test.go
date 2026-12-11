package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

func TestContainerVivifiesEachLevelOnce(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{})

	program, err := r.Load(`<?php
class Calls { public static $n = 0; }
function k($name) { Calls::$n += 1; return $name; }
$tree = [];
$tree[k("l1")][k("l2")] = "leaf";
$tree[k("l1")][k("l3")] ??= "second";
class Bag { public $rows = null; }
$bag = new Bag;
function f($b) { Calls::$n += 1; return $b; }
f($bag)->rows["k"] = 1;
f($bag)->rows["j"] ??= 2;
echo $tree["l1"]["l2"], $tree["l1"]["l3"], "|", $bag->rows["k"], $bag->rows["j"], "|", Calls::$n;
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if want := "leafsecond|12|6"; out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}
