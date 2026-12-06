package http_test

import (
	"context"
	"io"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps/http"
)

// newServer builds a server around a handler answering "pong" on every path,
// together with the runtime it belongs to. The handler is a plain net/http
// handler, not an HTTP\Mux; the tests here read the listening half alone. A Mux
// brings a worker pool. No test here covers that.
func newServer(t *testing.T, ctx context.Context) (*runner.Runtime, *http.Server) {
	t.Helper()

	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	rt.SetContext(ctx)

	server, err := http.NewServer(rt, "127.0.0.1:0", nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, _ = w.Write([]byte("pong"))
	}))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return rt, server
}

// get reads one response body over the loopback address.
func get(t *testing.T, addr string) string {
	t.Helper()

	response, err := nethttp.Get("http://" + addr + "/ping")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(body)
}

// TestServer covers construction. Building a server binds nothing and the test
// checks the two arguments, neither with a useful default. The address stays
// empty until listen() runs: a script that built a server has not taken a port
// yet.
func TestServer(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	rt.SetContext(context.Background())
	handler := nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) {})

	if _, err := http.NewServer(rt, "", handler); err == nil {
		t.Error("NewServer accepted an empty addr")
	} else if !strings.Contains(err.Error(), "addr is required") {
		t.Errorf("error = %v, want one naming addr", err)
	}

	// NewServer refuses a handler that answers no request, ahead of a nil
	// dereference on the first request.
	if _, err := http.NewServer(rt, "127.0.0.1:0", "not a handler"); err == nil {
		t.Error("NewServer accepted a handler that answers no requests")
	} else if !strings.Contains(err.Error(), "must answer requests") {
		t.Errorf("error = %v, want one naming the handler", err)
	}

	server, err := http.NewServer(rt, "127.0.0.1:0", handler, 4, 128)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	if got := server.Addr(); got != "" {
		t.Errorf("Addr() = %q on a server that has not listened, want empty", got)
	}
}

// TestServer_Listen covers binding the port. It returns the address the system
// picked; a script that bound port 0 can report it. It does not block: the
// script keeps running and calls wait() when it has nothing left.
//
// A second listen on a running server is an error, because the server still
// answers on the first address; a silent rebind would lose it.
func TestServer_Listen(t *testing.T) {
	t.Parallel()
	_, server := newServer(t, context.Background())
	t.Cleanup(server.Shutdown)

	bound, err := server.Listen()
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if bound == "" {
		t.Fatal("Listen returned no address")
	}
	if got := get(t, bound); got != "pong" {
		t.Errorf("body = %q, want pong", got)
	}

	again, err := server.Listen()
	if err == nil {
		t.Fatalf("a second Listen returned %q, want an error", again)
	}
	if !strings.Contains(err.Error(), "already listening") {
		t.Errorf("error = %v, want one naming the address already bound", err)
	}
	if got := server.Addr(); got != bound {
		t.Errorf("Addr() = %q after the refused Listen, want the first address %q", got, bound)
	}
}

// TestServer_Addr covers the address a script reads back. Addr() reads empty
// before listen(), and empty again once the server has stopped. The field
// answers where requests arrive; a stale address never does.
func TestServer_Addr(t *testing.T) {
	t.Parallel()
	_, server := newServer(t, context.Background())

	if got := server.Addr(); got != "" {
		t.Errorf("Addr() before Listen = %q, want empty", got)
	}

	bound, err := server.Listen()
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if got := server.Addr(); got != bound {
		t.Errorf("Addr() = %q, want the bound address %q", got, bound)
	}

	server.Shutdown()
	if got := server.Addr(); got != "" {
		t.Errorf("Addr() after Shutdown = %q, want empty", got)
	}
}

// TestServer_Shutdown covers the stop a register_shutdown_function callback
// makes. The callback runs when the script has already ended and has nowhere to
// put a failure; shutdown returns no value and throws no error. Calling it
// twice, or on a server that has not listened, is no error.
func TestServer_Shutdown(t *testing.T) {
	t.Parallel()
	_, server := newServer(t, context.Background())

	// A server that has not listened has nothing to stop.
	server.Shutdown()

	bound, err := server.Listen()
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if got := get(t, bound); got != "pong" {
		t.Errorf("body = %q, want pong", got)
	}

	server.Shutdown()
	// A second one is the same no-op as the first.
	server.Shutdown()

	if _, err := nethttp.Get("http://" + bound + "/ping"); err == nil {
		t.Error("the server was still answering after Shutdown")
	}

	// The port is free again; a new server can take the address.
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	rt.SetContext(context.Background())
	replacement, err := http.NewServer(rt, bound, nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {}))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	if _, err := replacement.Listen(); err != nil {
		t.Errorf("Listen on the released address: %v", err)
	}
	replacement.Shutdown()
}

// TestServer_Close covers the stop that drops what is in flight. A script
// calls it when a half-written reply costs nothing; it reports a failure that
// shutdown swallows, and reports nothing on a server that has not listened.
func TestServer_Close(t *testing.T) {
	t.Parallel()
	_, server := newServer(t, context.Background())

	if err := server.Close(); err != nil {
		t.Errorf("Close on a server that never listened = %v, want nil", err)
	}

	bound, err := server.Listen()
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if got := get(t, bound); got != "pong" {
		t.Errorf("body = %q, want pong", got)
	}

	if err := server.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := nethttp.Get("http://" + bound + "/ping"); err == nil {
		t.Error("the server was still answering after Close")
	}
	if got := server.Addr(); got != "" {
		t.Errorf("Addr() after Close = %q, want empty", got)
	}
	// Close and Shutdown each stop the server once, no matter how often a script
	// calls them or which arrives first.
	if err := server.Close(); err != nil {
		t.Errorf("a second Close = %v, want nil", err)
	}
	server.Shutdown()
}

// TestServer_Wait covers the condition a serving script blocks on. The clock
// belongs to the runtime; wait() returns when the script runs out of time or
// the client that started it goes away, and does not answer a signal of the
// server's own.
func TestServer_Wait(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	_, server := newServer(t, ctx)
	t.Cleanup(server.Shutdown)

	if _, err := server.Listen(); err != nil {
		t.Fatalf("Listen: %v", err)
	}

	returned := make(chan struct{})
	go func() {
		server.Wait()
		close(returned)
	}()

	// Still serving: the runtime's context is live and wait() holds.
	select {
	case <-returned:
		t.Fatal("Wait returned while the runtime context was live")
	case <-time.After(50 * time.Millisecond):
	}

	cancel()
	select {
	case <-returned:
	case <-time.After(5 * time.Second):
		t.Fatal("Wait did not return after the runtime context ended")
	}
}

// TestRegisterGoServer covers the host names the go runtime installs: the mux, the server and the abort checks.
func TestRegisterGoServer(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	http.RegisterGoServer(rt)
	for _, name := range []string{`Runtime\Go\Net\HTTP\Aborted`, `Runtime\Go\Net\HTTP\IgnoreUserAbort`} {
		if !rt.FunctionExists(name) {
			t.Errorf("%s is not installed", name)
		}
	}
}
