package http

import (
	nethttp "net/http"

	"github.com/titpetric/phpscript/runner"
)

// RegisterGoServer installs the server host under Runtime\Go, which runs a script as the handler: net/http routes and listens, and the mux calls PHP functions.
func RegisterGoServer(rt *runner.Runtime) {
	// Runtime\Go\Net\HTTP\ServeMux routes requests to PHP callables with net/http's patterns.
	rt.RegisterConstructor(`Runtime\Go\Net\HTTP\ServeMux`, func() *Mux { return NewMux(rt) })
	// Runtime\Go\Net\HTTP\Mux is ServeMux under the name phpscript spells it.
	rt.RegisterConstructor(`Runtime\Go\Net\HTTP\Mux`, func() *Mux { return NewMux(rt) })
	// Runtime\Go\Net\HTTP\Server listens on $addr and answers through $handler, with $workers and a queue depth.
	rt.RegisterConstructor(`Runtime\Go\Net\HTTP\Server`, func(addr string, handler any, workers ...int64) (*Server, error) {
		return NewServer(rt, addr, handler, workers...)
	})
	// Runtime\Go\Net\HTTP\Aborted reports whether the client of $r has gone.
	rt.RegisterFunc(`Runtime\Go\Net\HTTP\Aborted`, func(r *nethttp.Request) bool {
		return r != nil && r.Context().Err() != nil
	})
	// Runtime\Go\Net\HTTP\IgnoreUserAbort keeps the handler running when the client leaves.
	rt.RegisterFunc(`Runtime\Go\Net\HTTP\IgnoreUserAbort`, func() { rt.SetIgnoreUserAbort(true) })
}

// Register installs the HTTP\Client and HTTP\Request bindings on rt.
func Register(rt *runner.Runtime) {
	// HTTP\Request is one outbound request, a net/http request and a script
	// reads and writes it the way Go does: $request->method, $request->host,
	// $request->url->path, and $request->header->set($name, $value). Building one
	// sends nothing; a client does that with $client->send($request).
	rt.RegisterConstructor("HTTP\\Request", NewRequest)

	// HTTP\Client sends requests, one at a time with send() or all at once with
	// parallel(). It takes its settings as an associative array, and with no
	// argument builds a client with a 30 second timeout that follows redirects.
	rt.RegisterConstructor("HTTP\\Client", NewClient)

	// HTTP\Mux routes requests to the PHP functions that answer them. The mux is
	// net/http's ServeMux and $mux->handle("GET /users/{id}", $fn) takes the
	// patterns Go takes. It calls a handler with the response writer and the
	// request themselves.
	rt.RegisterConstructor("HTTP\\Mux", func() *Mux { return NewMux(rt) })

	// HTTP\Server listens on $addr and answers through $handler, an HTTP\Mux or
	// anything else that answers a request; $workers bounds how many requests the
	// server answers at once and defaults to the number of cores.
	// $server->listen() binds and returns the address, $server->wait() blocks
	// until the script runs out of time, and $server->shutdown() stops it,
	// letting what is in flight finish.
	rt.RegisterConstructor("HTTP\\Server", func(addr string, handler any, workers ...int64) (*Server, error) {
		return NewServer(rt, addr, handler, workers...)
	})
}
