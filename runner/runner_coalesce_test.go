package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestCoalesce covers `??=` for targets whose base or key runs script code, and
// the target php does not write: a byte the string already holds keeps its
// value.
func TestCoalesce(t *testing.T) {
	t.Parallel()

	t.Run("target once", func(t *testing.T) {
		var out strings.Builder
		r := mustNew(t, &out, rt.Options{})

		program, err := r.Load(`<?php
class Calls { public static $n = 0; }
function key_once() { Calls::$n += 1; return "k"; }
$held = ["k" => "held"];
$held[key_once()] ??= "stored";
$fresh = [];
$fresh[key_once()] ??= "stored";
$i = 1;
$t = [1 => "x"];
$t[$i++] ??= "first";
$t[$i++] ??= "second";
class Side { public $p = null; public static $one = null; }
function side() { Calls::$n += 1; if (Side::$one === null) { Side::$one = new Side; } return Side::$one; }
side()->p ??= "filled";
$name = "p";
$dyn = new Side;
$dyn->$name ??= "dyn";
echo $held["k"], "|", $fresh["k"], "|", $t[1], $t[2], "|", $i, "|", side()->p, "|", $dyn->p, "|", Calls::$n;
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}
		// Three calls: one per key_once and one for the receiver that stores. The
		// side() in the echo is the fourth.
		if want := "held|stored|xsecond|3|filled|dyn|4"; out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("string offset", func(t *testing.T) {
		var out strings.Builder
		r := mustNew(t, &out, rt.Options{})

		program, err := r.Load(`<?php
$s = "abc";
$s[0] ??= "z";
$o = new stdClass;
$o->set = "kept";
$o->set ??= "replaced";
$o->fresh ??= "written";
echo $s, "|", $o->set, "|", $o->fresh;
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "abc|kept|written"; out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})
}
