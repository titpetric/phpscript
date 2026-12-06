name: an import binds go's standard library packages under dotted names
description: >
  `import "strings"` binds the strings package as `strings`, and
  `import "path"` the lexical path package as `path`. The dotted name is the
  only spelling a script writes. php has no import statement and no Runtime
  namespace, so only phpscript defines the expected output.
options:
  areas:
    - 'Runtime\PS'
    - 'Runtime\PX'
    - 'Runtime\Go'
runner:
  php: false
---
<?php

import "path";
import "strings";

echo implode("|", strings.Fields("  a b   c ")), "\n";
echo strings.ToUpper("go"), " ", strings.Repeat("ab", 2), " ", strings.Index("chicken", "ken"), "\n";
echo path.Base("/a/b.txt"), " ", path.Dir("/a/b.txt"), " ", path.Ext("/a/b.txt"), " ", path.Join("a", "b", "../c"), "\n";
var_dump(path.IsAbs("a/b"));
---
a|b|c
GO abab 4
b.txt /a .txt a/c
bool(false)
