name: parse_url splits URLs into components
description: >
  The expected section is php's own output, so the matrix run compares the
  parser against the reference implementation.
---
<?php

var_dump(parse_url("http://user:pass@host:8080/path?q=1#frag"));
var_dump(parse_url("HTTP://EXAMPLE.COM/Path"));
var_dump(parse_url("//example.com/path?x=1"));
var_dump(parse_url("path"));
var_dump(parse_url("?q=1"));
var_dump(parse_url("#frag"));
var_dump(parse_url("http://host:"));
var_dump(parse_url("http://[::1]:8080/a"));
var_dump(parse_url("host:8080/path"));
var_dump(parse_url("mailto:user@example.com"));
var_dump(parse_url("http://"));
var_dump(parse_url("http://host:65536"));
var_dump(parse_url(""));
foreach ([PHP_URL_SCHEME, PHP_URL_HOST, PHP_URL_PORT, PHP_URL_USER, PHP_URL_PASS, PHP_URL_PATH, PHP_URL_QUERY, PHP_URL_FRAGMENT] as $c) {
	var_dump(parse_url("http://user:pass@host:8080/path?q=1#frag", $c));
}
var_dump(parse_url("http://host", PHP_URL_FRAGMENT));
try { parse_url("http://host", 8); } catch (ValueError $e) { echo $e->getMessage(), "\n"; }
---
array(8) {
  ["scheme"]=>
  string(4) "http"
  ["host"]=>
  string(4) "host"
  ["port"]=>
  int(8080)
  ["user"]=>
  string(4) "user"
  ["pass"]=>
  string(4) "pass"
  ["path"]=>
  string(5) "/path"
  ["query"]=>
  string(3) "q=1"
  ["fragment"]=>
  string(4) "frag"
}
array(3) {
  ["scheme"]=>
  string(4) "HTTP"
  ["host"]=>
  string(11) "EXAMPLE.COM"
  ["path"]=>
  string(5) "/Path"
}
array(3) {
  ["host"]=>
  string(11) "example.com"
  ["path"]=>
  string(5) "/path"
  ["query"]=>
  string(3) "x=1"
}
array(1) {
  ["path"]=>
  string(4) "path"
}
array(1) {
  ["query"]=>
  string(3) "q=1"
}
array(1) {
  ["fragment"]=>
  string(4) "frag"
}
array(2) {
  ["scheme"]=>
  string(4) "http"
  ["host"]=>
  string(4) "host"
}
array(4) {
  ["scheme"]=>
  string(4) "http"
  ["host"]=>
  string(5) "[::1]"
  ["port"]=>
  int(8080)
  ["path"]=>
  string(2) "/a"
}
array(3) {
  ["host"]=>
  string(4) "host"
  ["port"]=>
  int(8080)
  ["path"]=>
  string(5) "/path"
}
array(2) {
  ["scheme"]=>
  string(6) "mailto"
  ["path"]=>
  string(16) "user@example.com"
}
bool(false)
bool(false)
array(1) {
  ["path"]=>
  string(0) ""
}
string(4) "http"
string(4) "host"
int(8080)
string(4) "user"
string(4) "pass"
string(5) "/path"
string(3) "q=1"
string(4) "frag"
NULL
parse_url(): Argument #2 ($component) must be a valid URL component identifier, 8 given
