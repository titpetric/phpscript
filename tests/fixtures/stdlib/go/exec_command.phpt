name: os/exec runs a command and its error carries the status
description: >
  os/exec binds go's own package: Command builds the command, Output captures
  stdout, and a non-zero exit raises the *exec.ExitError that carries the
  status and stderr. A script checks the failure in a catch clause declaring
  error, as go checks a non-nil error.
runtime: go
---
<?php

import "os/exec";

$cmd = exec.Command("sh", "-c", "echo out");
echo $cmd->Output();

$fail = exec.Command("sh", "-c", "echo err >&2; exit 3");
try {
    $fail->Output();
} catch (error $e) {
    echo $e->ExitCode(), "\n";
    echo $e->Stderr;
}
---
out
3
err
