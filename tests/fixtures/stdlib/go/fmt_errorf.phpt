name: fmt.Errorf formats an error the go runtime catches as error
description: >
  fmt.Errorf returns a go error whose message is the format applied to its
  arguments, and the call raises it. The catch binds the error the statement
  raised, as go's `if err != nil` reads it. php has no go fmt package and only
  phpscript defines the expected output.
runtime: go
---
<?php

import "fmt";

try {
    throw fmt.Errorf("failed: %d", 42);
} catch (error $e) {
    echo $e, "\n";
}
---
failed: 42
