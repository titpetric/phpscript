name: apcu stores and retrieves values
description: >
  The APCu functions map onto SharedMemory. php cannot run the fixture without
  the extension, so the expectations are phpscript's own.
runner:
  php: false
---
<?php

var_dump(apcu_enabled());
var_dump(apcu_store("answer", 42), apcu_fetch("answer"));
var_dump(apcu_fetch("missing"));
var_dump(apcu_exists("answer"), apcu_exists("missing"));
var_dump(apcu_add("answer", 1), apcu_add("other", 1), apcu_fetch("other"));
apcu_store(["x" => "one", "y" => [1, 2]]);
var_dump(apcu_fetch("y"));
var_dump(apcu_fetch(["answer", "x", "missing"]));
var_dump(apcu_exists(["answer", "missing", "x"]));
var_dump(apcu_inc("counter"), apcu_inc("counter"), apcu_dec("counter", 2));
var_dump(apcu_store("not-int", "text"), apcu_inc("not-int"));
var_dump(apcu_cas("counter", 0, 10), apcu_cas("counter", 0, 20), apcu_fetch("counter"));
var_dump(apcu_delete("answer"), apcu_delete("missing"), apcu_delete(["x", "missing"]));
var_dump(apcu_entry("lazy", function ($key) { return "gen:" . $key; }));
var_dump(apcu_entry("lazy", function ($key) { return "again"; }));
var_dump(apcu_clear_cache(), apcu_exists("lazy"));
var_dump(apcu_cache_info()["num_entries"], apcu_key_info("missing"));
---
bool(true)
bool(true)
int(42)
bool(false)
bool(true)
bool(false)
bool(false)
bool(true)
int(1)
array(2) {
  [0]=>
  int(1)
  [1]=>
  int(2)
}
array(2) {
  ["answer"]=>
  int(42)
  ["x"]=>
  string(3) "one"
}
array(2) {
  ["answer"]=>
  bool(true)
  ["x"]=>
  bool(true)
}
int(1)
int(2)
int(0)
bool(true)
bool(false)
bool(true)
bool(false)
int(10)
bool(true)
bool(false)
array(1) {
  [0]=>
  string(7) "missing"
}
string(8) "gen:lazy"
string(8) "gen:lazy"
bool(true)
bool(false)
int(0)
NULL
