package ps_test

import (
	"strings"
	"testing"
)

func TestUnserializeScalars(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
var_dump(unserialize("N;"));
var_dump(unserialize("b:1;"));
var_dump(unserialize("b:0;"));
var_dump(unserialize("i:-7;"));
var_dump(unserialize("d:1.5;"));
var_dump(unserialize('s:3:"a"b";'));
var_dump(unserialize("a:2:{i:0;s:1:\"x\";i:1;b:1;}trailing"));`)
	for _, want := range []string{"NULL\n", "bool(true)\n", "bool(false)\n", "int(-7)\n", "float(1.5)\n", `string(3) "a"b"`, "string(1) \"x\"\n  [1]=>\n  bool(true)\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("unserialize output missing %q:\n%s", want, got)
		}
	}
}

func TestUnserializeObjectDefaults(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Point {
	public $x = 1;
	public $y = 2;
	public function __construct() { $this->x = 99; }
}
$a = unserialize('O:5:"Point":0:{}');
echo $a->x, ",", $a->y, "\n";
$b = unserialize('O:5:"Point":1:{s:1:"x";i:10;}');
echo $b->x, ",", $b->y, "\n";
echo serialize($b), "\n";`)
	want := "1,2\n10,2\nO:5:\"Point\":2:{s:1:\"x\";i:10;s:1:\"y\";i:2;}\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnserializeObjectVisibility(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Box { public $a = 1; private $b = 2; protected $c = 3; }
$in = 'O:3:"Box":3:{s:1:"a";i:10;s:6:"' . "\x00Box\x00b" . '";i:20;s:4:"' . "\x00*\x00c" . '";i:30;}';
echo serialize(unserialize($in));`)
	want := "O:3:\"Box\":3:{s:1:\"a\";i:10;s:6:\"\x00Box\x00b\";i:20;s:4:\"\x00*\x00c\";i:30;}"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnserializeIncompleteClass(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Hidden { public $x = 1; }
$o = unserialize('O:6:"Hidden":1:{s:1:"x";i:7;}', array("allowed_classes" => false));
echo get_class($o), "\n";
$vars = get_object_vars($o);
echo $vars["__PHP_Incomplete_Class_Name"], ":", $vars["x"], "\n";
echo serialize($o), "\n";
var_dump(unserialize('O:7:"Missing":0:{}'));`)
	if !strings.Contains(got, "__PHP_Incomplete_Class\nHidden:7\nO:6:\"Hidden\":1:{s:1:\"x\";i:7;}\n") || !strings.Contains(got, "object(__PHP_Incomplete_Class)") {
		t.Errorf("got %q", got)
	}
}

func TestUnserializeAllowedClasses(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
class Allowed { public $x = 1; }
$a = unserialize('O:7:"Allowed":0:{}', array("allowed_classes" => array("allowed")));
echo get_class($a), "\n";
$b = unserialize('O:7:"Allowed":0:{}', array("allowed_classes" => array("Other")));
echo get_class($b), "\n";`)
	want := "Allowed\n__PHP_Incomplete_Class\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnserializeOptionsErrors(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
foreach (array(null, "yes") as $bad) {
	try {
		unserialize("N;", $bad);
	} catch (TypeError $e) {
		echo "TypeError\n";
	}
}
try {
	unserialize("N;", array("allowed_classes" => "yes"));
} catch (TypeError $e) {
	echo "TypeError\n";
}
try {
	unserialize("N;", array("max_depth" => -1));
} catch (ValueError $e) {
	echo "ValueError\n";
}`)
	want := "TypeError\nTypeError\nTypeError\nValueError\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestUnserializeMaxDepth(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
$nested = "a:1:{i:0;a:1:{i:0;i:1;}}";
var_dump(unserialize($nested, array("max_depth" => 1)));
var_dump(unserialize($nested, array("max_depth" => 2)));
var_dump(unserialize($nested, array("max_depth" => 0)));`)
	if !strings.Contains(got, "bool(false)") {
		t.Errorf("max_depth 1 accepted the exceeded input:\n%s", got)
	}
	if strings.Count(got, "int(1)") != 2 {
		t.Errorf("max_depth 2 or 0 rejected valid input:\n%s", got)
	}
}

func TestUnserializeMalformed(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
foreach (array("", "bad", "b:2;", 's:5:"abc";', "a:1:{i:0;i:1;", "a:2:{i:0;i:1;}", "r:1;", "R:9;") as $input) {
	var_dump(unserialize($input));
}`)
	if strings.Count(got, "bool(false)") != 8 {
		t.Errorf("malformed inputs were not all rejected:\n%s", got)
	}
}

func TestUnserializeReferences(t *testing.T) {
	t.Parallel()
	got := runPHP(t, `<?php
$a = unserialize('a:2:{i:0;s:1:"x";i:1;R:2;}');
echo $a[0], $a[1], "\n";
$o = unserialize('a:2:{i:0;O:8:"stdClass":0:{}i:1;r:2;}');
var_dump($o[0] === $o[1]);
var_dump(unserialize('a:2:{i:0;s:1:"x";i:1;r:2;}'));`)
	if !strings.HasPrefix(got, "xx\nbool(true)\n") || !strings.Contains(got, "bool(false)") {
		t.Errorf("got %q", got)
	}
}
