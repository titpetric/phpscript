<?php

// @route GET /

// The same API as testdata/phpscript-http-bridge/server.php, in the shape a
// phpscript application takes: one file per endpoint, the annotation above as
// the whole routing table, and the request in the superglobals. The program
// builds no router and holds no handler.
//
// This is Path A, a runtime per request. The bridge is Path B, workers forked
// once at listen(). A number from one never belongs in a table with a number
// from the other.

header("Content-Type: text/plain; charset=utf-8");

$body = "phpscript test server

GET  /             this page ('{\$}' anchors it; a bare
                   'GET /' is a net/http subtree and would
                   answer for every path nothing else claimed)
GET  /hello        a greeting
GET  /users/{id}   reads a path value
POST /echo         reports the request it was given
GET  /slow         holds the connection, and notices if you leave
GET  /info         phpinfo()
";

echo $body;
