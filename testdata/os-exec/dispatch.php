<?php

use Runtime\Go;

import "os/exec";

$cmd = exec.Command("curl", "-s", "https://wttr.in/?format=3");
try {
    echo $cmd->Output();
} catch (error $e) {
    echo "curl failed: ", $e, "\n";
}
