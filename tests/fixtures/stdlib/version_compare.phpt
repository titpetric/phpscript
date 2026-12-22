name: version_compare orders version strings
description: >
  The expected section is php's own output, so the matrix run compares the
  ordering and operator handling against the reference implementation.
---
<?php

var_dump(version_compare("1.0", "1.0.0"));
var_dump(version_compare("1.2", "1.10"));
var_dump(version_compare("1.2a", "1.2"));
var_dump(version_compare("1.0RC1", "1.0"));
var_dump(version_compare("1.0dev", "1.0alpha"));
var_dump(version_compare("1.0alpha", "1.0-beta"));
var_dump(version_compare("1.0-beta", "1.0-rc"));
var_dump(version_compare("1.0-rc", "1.0"));
var_dump(version_compare("1.0pl1", "1.0"));
var_dump(version_compare("1.0.0-p1", "1.0.0-pl1"));
var_dump(version_compare("1.0.0", "1.0.0-dev"));
var_dump(version_compare("1.0.0RC1", "1.0.0rc1"));
var_dump(version_compare("1.0_1", "1.0.1"));
var_dump(version_compare("1.0foo", "1.0bar"));
var_dump(version_compare("1.2", "1.10", "<"));
var_dump(version_compare("1.2", "1.10", "ge"));
var_dump(version_compare("1.0", "1.0", "eq"));
var_dump(version_compare("1.0", "1.0", "ne"));
try { version_compare("1", "1", "bad"); } catch (ValueError $e) { echo $e->getMessage(), "\n"; }
---
int(-1)
int(-1)
int(-1)
int(-1)
int(-1)
int(-1)
int(-1)
int(-1)
int(1)
int(0)
int(1)
int(0)
int(0)
int(-1)
bool(true)
bool(false)
bool(true)
bool(false)
version_compare(): Argument #3 ($operator) must be a valid comparison operator
