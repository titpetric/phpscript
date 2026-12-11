package ps_test

import (
	"context"
	"io"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	http "github.com/titpetric/phpscript/stdlib/ps"
)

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

func TestServer_Shutdown(t *testing.T) {
	t.Parallel()
	_, server := newServer(t, context.Background())

	server.Shutdown()

	bound, err := server.Listen()
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	if got := get(t, bound); got != "pong" {
		t.Errorf("body = %q, want pong", got)
	}

	server.Shutdown()
	server.Shutdown()

	if _, err := nethttp.Get("http://" + bound + "/ping"); err == nil {
		t.Error("the server was still answering after Shutdown")
	}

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
	if err := server.Close(); err != nil {
		t.Errorf("a second Close = %v, want nil", err)
	}
	server.Shutdown()
}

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
