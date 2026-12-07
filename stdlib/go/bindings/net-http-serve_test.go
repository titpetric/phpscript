package bindings_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// serveSource prints the bound address and serves on that listener.
const serveSource = `<?php
import "net";
import "net/http";

$listener = net.Listen("tcp", "127.0.0.1:0");
echo $listener->addr()->string() . "\n";
http.Serve($listener, http.NewServeMux());
`

// TestServe covers Serve: it answers a request and returns on cancellation.
func TestServe(t *testing.T) {
	program, err := parser.Parse(serveSource)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader, writer := io.Pipe()
	rt := testutil.Runtime(t, writer, runner.Options{Runtime: runner.RuntimeGo})
	rt.SetContext(ctx)
	stdlib.Register(rt)

	done := make(chan error, 1)
	go func() {
		done <- rt.Run(program)
	}()

	response, err := http.Get("http://" + serveAddress(t, reader) + "/missing")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not return after the context ended")
	}
}

// serveAddress reads the address the script printed.
func serveAddress(t *testing.T, reader io.Reader) string {
	t.Helper()

	lines := make(chan string, 1)
	go func() {
		line, err := bufio.NewReader(reader).ReadString('\n')
		if err != nil {
			line = ""
		}
		lines <- strings.TrimSpace(line)
	}()

	select {
	case line := <-lines:
		if line == "" {
			t.Fatal("the script printed no address")
		}
		return line
	case <-time.After(5 * time.Second):
		t.Fatal("the script printed no address")
		return ""
	}
}
