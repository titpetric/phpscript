<?php

use Runtime\Go;

import "os";

$r = os.Exec("curl", "-s", "https://wttr.in/?format=3");
echo $r["stdout"], $r["stderr"];
if ($r["code"] != 0) {
	echo "curl exited ", $r["code"], "\n";
}
