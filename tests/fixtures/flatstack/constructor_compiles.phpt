name: PHP constructors compile to bytecode
description: >
  A class constructor is a method the flatstack compiler now lowers with the
  rest of the class. Construction allocates the instance and its field defaults
  through the host and runs the constructor body as a native bytecode frame,
  instead of delegating the whole program to the interpreter.
---
<?php

class Counter
{
	public $start = 10;
	public $step = 2;
	public $total;

	public function __construct($step = 2)
	{
		$this->step = $step;
		$this->total = $this->start;
	}

	public function bump($times = 1)
	{
		for ($i = 0; $i < $times; $i++) {
			$this->total += $this->step;
		}
		return $this->total;
	}
}

$default = new Counter();
echo $default->bump(), "\n";
$fast = new Counter(5);
echo $fast->bump(2), "\n";

$name = "Counter";
$dynamic = new $name(3);
echo $dynamic->bump(), "\n";
?>
---
12
20
13
