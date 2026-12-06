package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestAssign covers the lvalue shapes an assignment reaches, the value each
// form answers, and the compound operators.
func TestAssign(t *testing.T) {
	t.Parallel()

	t.Run("targets", func(t *testing.T) {
		var out strings.Builder
		r := mustNew(t, &out, rt.Options{})

		program, err := r.Load(`<?php
$n = 1;
$n += 2;
$rows["a"]["b"] = "deep";
$rows[] = "appended";
$obj = new stdClass;
$obj->name = "ada";
$obj->name .= "!";
list($first, $second) = ["one", "two"];
unset($rows["a"], $nothing);
echo $n, "|", $rows[0], "|", $rows["a"] === null ? "gone" : "kept", "|", $obj->name, "|", $first, $second;
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "3|appended|gone|ada!|onetwo"; out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("value", func(t *testing.T) {
		var out strings.Builder
		r := mustNew(t, &out, rt.Options{})

		program, err := r.Load(`<?php
$a = [];
$x = $a["k"] = 1;
$o = new stdClass;
$y = $o->p = 2;
$counts = ["hits" => 1];
$z = $counts["hits"] += 2;
$deep = [];
$w = $deep["a"]["b"] ??= "leaf";
function t($tag, $value) { echo $tag; return $value; }
$order = [];
$order[t("K", "k")] = t("V", 3);
$i = 0;
$m = [];
$m[$i++] = $i;
echo "|", $x, $y, $z, $w, "|", $order["k"], "|", $m[0], $i;
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}
		// KV and not VK, and `$m[$i++] = $i` stores the stepped $i under the key
		// the store read first.
		if want := "KV|123leaf|3|11"; out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("read lvalue", func(t *testing.T) {
		var out strings.Builder
		r := mustNew(t, &out, rt.Options{})

		program, err := r.Load(`<?php
$n = 5;
$n++;
$counts["key"] = 1;
$counts["key"]++;
echo $n, "|", $counts["key"];
`)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.Run(program); err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "6|2"; out.String() != want {
			t.Errorf("output = %q, want %q", out.String(), want)
		}
	})

	t.Run("compound", func(t *testing.T) {
		out, err := runGlobals(t, nil, `<?php
$a = 7; $a %= 3;
$b = 2; $b **= 3;
$c = 6; $c &= 3;
$d = 1; $d <<= 3;
$e = "n="; $e .= 7;
echo $a, $b, $c, $d, $e;
`)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if want := "1828n=7"; out != want {
			t.Errorf("output = %q, want %q", out, want)
		}

		_, err = runGlobals(t, nil, `<?php $x = 1; $x <<= -1;`)
		if err == nil {
			t.Error("a negative shift count reported no error through the compound form")
		}
	})
}
