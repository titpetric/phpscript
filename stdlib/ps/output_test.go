package ps_test

import (
	"testing"
)

func TestVarExport(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_export([1, 2, 3]);
echo "\n";
var_export(['a' => 1, 'b' => [2, 3]]);
echo "\n";
var_export("it's");
echo "\n";
var_export(1.0);
echo "\n";
var_export([true, false, null, 0.1]);
echo "\n";`)

	want := "array (\n  0 => 1,\n  1 => 2,\n  2 => 3,\n)\n" +
		"array (\n  'a' => 1,\n  'b' => \n  array (\n    0 => 2,\n    1 => 3,\n  ),\n)\n" +
		"'it\\'s'\n" +
		"1.0\n" +
		"array (\n  0 => true,\n  1 => false,\n  2 => NULL,\n  3 => 0.1,\n)\n"
	if got != want {
		t.Errorf("var_export =\n%q\nwant\n%q", got, want)
	}
}

func TestVarExportReturn(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
$source = var_export([1], true);
echo "[", $source, "]";`)

	want := "[array (\n  0 => 1,\n)]"
	if got != want {
		t.Errorf("var_export with return = %q, want %q", got, want)
	}
}

func TestVarDump(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump("héllo");
var_dump(0.1 + 0.2);
var_dump([1 => "a", "k" => [true]]);`)

	want := "string(6) \"héllo\"\n" +
		"float(0.30000000000000004)\n" +
		"array(2) {\n  [1]=>\n  string(1) \"a\"\n  [\"k\"]=>\n  array(1) {\n    [0]=>\n    bool(true)\n  }\n}\n"
	if got != want {
		t.Errorf("var_dump =\n%q\nwant\n%q", got, want)
	}
}

func TestPrintR(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
print_r([1, 2]);
print_r(['a' => ['b' => 1]]);
echo print_r("plain", true), "\n";
echo print_r(0.1 + 0.2, true), "\n";`)

	want := "Array\n(\n    [0] => 1\n    [1] => 2\n)\n" +
		"Array\n(\n    [a] => Array\n        (\n            [b] => 1\n        )\n\n)\n" +
		"plain\n" +
		"0.3\n"
	if got != want {
		t.Errorf("print_r =\n%q\nwant\n%q", got, want)
	}
}
