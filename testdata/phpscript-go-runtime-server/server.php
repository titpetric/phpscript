<?php

// A server on the go runtime namespace: phpscript.yml sets runtime: go, and
// the source imports go's packages and uses go's request and response types.
//
//	phpscript -f testdata/phpscript-go-runtime-server/phpscript.yml \
//	    run testdata/phpscript-go-runtime-server/server.php
//
// TESTSERVER_ADDR and TESTSERVER_WORKERS override the address and how many
// requests the server answers at once. Ctrl-C stops it; SIGHUP reads the file
// again. There is no time limit under this runtime: the process runs until it
// is signalled.

import "net"
import "net/http"
import "encoding/json"
import "os"
import "time"
import "fmt"

class Server {
	function config(): array {
		$addr = getenv("TESTSERVER_ADDR")
		if ($addr == null) {
			$addr = "127.0.0.1:8099"
		}
		return {"addr": $addr}
	}

	// $this->index is the method read without parentheses, a callable bound to
	// this object, and handle() registers it.
	function mount(): http.ServeMux {
		$mux = http.NewServeMux()

		// '{$}' anchors the root; a bare 'GET /' is a ServeMux subtree.
		$mux->handle('GET /{$}', $this->index)
		$mux->handle("GET /hello", $this->hello)
		$mux->handle("GET /users/{id}", $this->showUser)
		$mux->handle("POST /echo", $this->echoRequest)
		$mux->handle("GET /slow", $this->slow)
		$mux->handle("GET /info", $this->info)
		return $mux
	}

	// The route table is one body string and one echo, the shape every other
	// test server writes.
	function index(http.ResponseWriter $w, *http.Request $r) {
		$w->header()->set("Content-Type", "text/plain; charset=utf-8")
		$body = "phpscript test server

GET  /             this page ('{\$}' anchors it; a bare
                   'GET /' is a net/http subtree and would
                   answer for every path nothing else claimed)
GET  /hello        a greeting
GET  /users/{id}   reads a path value
POST /echo         reports the request it was given
GET  /slow         holds the connection, and notices if you leave
GET  /info         reports the runtime
"
		echo $body
	}

	function hello(http.ResponseWriter $w, *http.Request $r) {
		$w->header()->set("Content-Type", "text/plain; charset=utf-8")
		$name = $r->url->query()->get("name")
		if ($name == "") {
			$name = "world"
		}
		echo "hello " . $name . "\n"
	}

	function showUser(http.ResponseWriter $w, *http.Request $r) {
		$w->header()->set("Content-Type", "application/json")
		json.NewEncoder($w)->encode({"id": $r->pathValue("id"), "path": $r->url->path})
	}

	function echoRequest(http.ResponseWriter $w, *http.Request $r) {
		$w->header()->set("Content-Type", "application/json")
		json.NewEncoder($w)->encode({
			"method": $r->method,
			"path": $r->url->path,
			"query": $r->url->rawQuery,
			"user_agent": $r->userAgent(),
			"name": $r->formValue("name"),
		})
	}

	function slow(http.ResponseWriter $w, *http.Request $r) {
		$ticks = 0
		while ($ticks < 20) {
			time.Sleep("100ms")
			$ticks++
			if ($r->context()->err() != null) {
				break
			}
		}

		if ($r->context()->err() != null) {
			fmt.Fprintf(os.Stderr, "aborted after %d ticks, response skipped\n", $ticks)
			return
		}

		$w->header()->set("Content-Type", "text/plain; charset=utf-8")
		echo "waited " . $ticks . " ticks, still connected\n"
	}

	function info(http.ResponseWriter $w, *http.Request $r) {
		$w->header()->set("Content-Type", "application/json")
		json.NewEncoder($w)->encode({
			"sapi": "go",
			"method": $r->method,
			"path": $r->url->path,
			"host": $r->host,
		})
	}

	function run() {
		$config = $this->config()

		// Ctrl-C, SIGTERM and SIGHUP stop the served run through the runtime context.
		$listener = net.Listen("tcp", $config["addr"])

		echo "serving on http://" . $listener->addr()->string() . " until the process is signalled\n"

		http.Serve($listener, $this->mount())
	}
}

$srv = new Server
$srv->run()
