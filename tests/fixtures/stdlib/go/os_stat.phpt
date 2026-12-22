name: os.Stat exposes FileInfo methods and FileMode bits
description: >
  os binds go's own Stat and Lstat: the FileInfo they return answers Name,
  Size, Mode, ModTime, IsDir and Sys, its Mode answers go's FileMode methods,
  and a missing path raises the error os.IsNotExist recognizes. php has no
  import statement or Runtime namespace, so only phpscript defines this output.
runner:
  php: false
---
<?php

import "os";

$info = os.Stat(".");
var_dump($info->IsDir());
var_dump($info->Mode()->IsDir());
var_dump($info->Name() != "");
var_dump($info->Size() >= 0);
var_dump($info->ModTime()->Unix() > 0);
var_dump($info->Mode()->Type() == os.ModeDir);
var_dump(os.Lstat(".")->IsDir());
var_dump(os.SameFile($info, os.Stat(".")));

try {
    os.Stat(".phpscript-os-stat-missing-9c1");
} catch (error $e) {
    var_dump(os.IsNotExist($e));
    var_dump($e->GetMessage() != "");
}

$future = $info->ModTime()->Add("0s");
var_dump($future->Before($info->ModTime()));
---
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(true)
bool(false)
