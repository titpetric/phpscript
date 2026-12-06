name: a PHP callable fills a net/http handler argument
description: >
  net/http takes an http.Handler where a script passes a closure or a function
  name. The runtime converts the callable to an http.HandlerFunc and answers
  each request on a worker fork. php has no net/http, so only phpscript defines
  this output.
runner:
  flatstack: false
  php: false
---
<?php

use Runtime\Go;

import "net/http";

function answer($w, $r) {
	echo "ok";
}

$mux = http.NewServeMux();
$mux->handle("GET /x", "answer");
$mux->handle("GET /y", function ($w, $r) {
	echo "ok";
});

echo "registered\n";
---
registered
