name: a Go binding error answers to the Exception class
description: >
  A Go binding's returned error has no PHP class of its own. A catch clause
  takes it for Exception, and get_class reports that same class instead of the
  internal Go type name.
runner:
  php: false
---
<?php
try {
	$storage = new Storage;
	$storage->get("missing");
} catch (Exception $e) {
	echo get_class($e), "\n";
}
?>
---
Exception
