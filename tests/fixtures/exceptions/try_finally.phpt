name: try finally without catch
description: >
  A try block with a finally block and no catch clause runs its finally block
  on every exit, and an exception inside it keeps propagating after the finally
  block has run.
---
<?php

function announce($label)
{
	try {
		echo "try:", $label, "\n";
	} finally {
		echo "finally:", $label, "\n";
	}
}

announce("normal");

try {
	try {
		throw new RuntimeException("boom");
	} finally {
		echo "finally:thrown\n";
	}
} catch (RuntimeException $e) {
	echo "caught:", $e->getMessage(), "\n";
}

$result = 0;
try {
	try {
		$result = 1;
	} finally {
		$result += 2;
	}
} catch (Exception $e) {
	echo "unexpected\n";
}
echo "result:", $result, "\n";
?>
---
try:normal
finally:normal
finally:thrown
caught:boom
result:3
