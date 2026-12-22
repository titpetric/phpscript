name: serialize encodes PHP values
description: >
  The expected section is php's own output, so the matrix run compares the
  serialization format against the reference implementation.
---
<?php

echo serialize(null), "\n";
echo serialize(true), "\n";
echo serialize(false), "\n";
echo serialize(42), "\n";
echo serialize(-7), "\n";
echo serialize(1.5), "\n";
echo serialize(1.0), "\n";
echo serialize("a\"b\\c"), "\n";
echo serialize([]), "\n";
echo serialize([1, 2]), "\n";
echo serialize(["a" => 1, "b" => [true, null]]), "\n";
class Point {
	public $x = 1;
	public $y = 2;
}
echo serialize(new Point), "\n";
---
N;
b:1;
b:0;
i:42;
i:-7;
d:1.5;
d:1;
s:5:"a"b\c";
a:0:{}
a:2:{i:0;i:1;i:1;i:2;}
a:2:{s:1:"a";i:1;s:1:"b";a:2:{i:0;b:1;i:1;N;}}
O:5:"Point":2:{s:1:"x";i:1;s:1:"y";i:2;}
