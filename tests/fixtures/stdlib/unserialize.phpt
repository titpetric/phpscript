name: unserialize decodes PHP values
description: >
  The expected section is php's own output, so the matrix run compares the
  decoded values and their round trip against the reference implementation.
---
<?php
function check($input) {
	echo serialize(unserialize($input)), "\n";
}

check("N;");
check("b:1;");
check("b:0;");
check("i:42;");
check("i:-7;");
check("d:1.5;");
check("d:INF;");
check('s:5:"a"b\\c";');
check("a:2:{i:0;s:1:\"x\";i:1;b:1;}");
check("a:1:{s:2:\"10\";i:1;}");

class Point {
	public $x = 1;
	public $y = 2;
	public function __construct() { $this->x = 99; }
}
$p = unserialize('O:5:"Point":1:{s:1:"x";i:10;}');
echo $p->x, ",", $p->y, "\n";
echo serialize($p), "\n";

class Secret {
	public $a = 1;
	private $b = 2;
	protected $c = 3;
	public function sum() { return $this->a + $this->b + $this->c; }
}
$in = 'O:6:"Secret":3:{s:1:"a";i:10;s:9:"' . "\x00Secret\x00b" . '";i:20;s:4:"' . "\x00*\x00c" . '";i:30;}';
echo unserialize($in)->sum(), "\n";

$hidden = unserialize('O:6:"Hidden":1:{s:1:"x";i:7;}', array("allowed_classes" => false));
echo get_class($hidden), "\n";
$vars = get_object_vars($hidden);
echo $vars["__PHP_Incomplete_Class_Name"], ":", $vars["x"], "\n";
echo serialize($hidden), "\n";

$allowed = unserialize('O:5:"Point":0:{}', array("allowed_classes" => array("point")));
echo get_class($allowed), "\n";

$refs = unserialize('a:2:{i:0;s:1:"x";i:1;R:2;}');
echo $refs[0], $refs[1], "\n";
$pair = unserialize('a:2:{i:0;O:8:"stdClass":0:{}i:1;r:2;}');
echo $pair[0] === $pair[1] ? "same" : "different", "\n";

try {
	unserialize("N;", null);
} catch (TypeError $e) {
	echo get_class($e), "\n";
}
try {
	unserialize("N;", array("max_depth" => -1));
} catch (ValueError $e) {
	echo get_class($e), "\n";
}
---
N;
b:1;
b:0;
i:42;
i:-7;
d:1.5;
d:INF;
s:5:"a"b\c";
a:2:{i:0;s:1:"x";i:1;b:1;}
a:1:{i:10;i:1;}
10,2
O:5:"Point":2:{s:1:"x";i:10;s:1:"y";i:2;}
60
__PHP_Incomplete_Class
Hidden:7
O:6:"Hidden":1:{s:1:"x";i:7;}
Point
xx
same
TypeError
ValueError
