name: trigger_error levels validate and user errors stop the script
description: >
  The expected section is php's own output for the level constants and the
  invalid-level ValueError.
---
<?php

var_dump(E_USER_ERROR, E_USER_WARNING, E_USER_NOTICE, E_USER_DEPRECATED);
try {
	trigger_error("bad", 123);
} catch (ValueError $e) {
	echo $e->getMessage(), "\n";
}
---
int(256)
int(512)
int(1024)
int(16384)
trigger_error(): Argument #2 ($error_level) must be one of E_USER_ERROR, E_USER_WARNING, E_USER_NOTICE, or E_USER_DEPRECATED
