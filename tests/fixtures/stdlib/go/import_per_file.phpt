name: an import binds the file that writes it and reaches no other file
description: >
  `import "strings"` names a package in the file it sits in. A file the entry
  includes parses on its own, so it writes its own import line; the entry's
  import leaves the name unbound there, and the same call reads as php's
  concatenation. php has no import statement and no Runtime namespace, so only
  phpscript defines this output.
options:
  areas:
    - 'Runtime\PS'
    - 'Runtime\PX'
    - 'Runtime\Go'
runner:
  php: false
---
<?php

import "strings";

echo strings.ToUpper("entry"), "\n";

include "import_per_file_helper.php";
---
ENTRY
helper: no import
