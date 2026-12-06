package http

import (
	"context"
	"fmt"
	"net"
	nethttp "net/http"
	"sync"
	"time"

	"github.com/titpetric/phpscript/runner"
)

// shutdownGrace bounds a graceful shutdown at one second for requests in flight.
const shutdownGrace = time.Second

// Server listens and answers, like net/http's Server. A ServeMux answers
// neither way. The vocabulary is Go's: listen(), then shutdown() to let the
// requests in flight finish, or close() to drop them.
type Server struct {
	rt      *runner.Runtime
	addr    string
	handler nethttp.Handler
	workers int
	queue   int

	// mu guards the running server. listen starts the server, and shutdown
	// stops the server. A register_shutdown_function callback reaches shutdown
	// from a different place in the script than listen.
	mu      sync.Mutex
	server  *nethttp.Server
	bound   string
	stopped chan struct{}
}

// NewServer builds a server for $addr answering through $handler; listen() binds the address.
func NewServer(rt *runner.Runtime, addr string, handler any, workers ...int64) (*Server, error) {
	if addr == "" {
		return nil, fmt.Errorf("HTTP\\Server: addr is required")
	}
	routed, ok := handler.(nethttp.Handler)
	if !ok {
		return nil, fmt.Errorf("HTTP\\Server: handler must answer requests, %T does not", handler)
	}
	count, depth := 0, 0
	if len(workers) > 0 {
		count = int(workers[0])
	}
	if len(workers) > 1 {
		depth = int(workers[1])
	}
	return &Server{rt: rt, addr: addr, handler: routed, workers: count, queue: depth}, nil
}

// Listen binds the address, starts answering, and returns the address it bound.
func (s *Server) Listen() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.server != nil {
		return "", fmt.Errorf("HTTP\\Server::listen: already listening on %s", s.bound)
	}

	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return "", fmt.Errorf("HTTP\\Server::listen: %w", err)
	}
	// The forks handlers run on, built here and not at the mux: a mux
	// a Go host drives directly should not pay for a pool it never serves from.
	// Each writes nowhere by default; a request pushes its response writer on
	// for the length of the call.
	if routed, ok := s.handler.(*Mux); ok {
		routed.usePool(runner.NewPool(s.rt, s.workers, s.queue, nil))
	}
	// Held locally as well as on the struct: shutdown() takes the fields back
	// to nil as soon as the script calls it. This goroutine outlives that.
	server := &nethttp.Server{Handler: s.handler}
	stopped := make(chan struct{})
	s.server, s.stopped = server, stopped
	s.bound = listener.Addr().String()

	go func() {
		defer close(stopped)
		_ = server.Serve(listener)
	}()
	return s.bound, nil
}

// Wait blocks until the script runs out of time or its client leaves.
func (s *Server) Wait() {
	<-s.rt.Context().Done()
}

// Shutdown stops the server with a second of grace, then Close, and returns no value.
func (s *Server) Shutdown() {
	server, stopped := s.take()
	if server == nil {
		return
	}
	grace, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := server.Shutdown(grace); err != nil {
		_ = server.Close()
	}
	<-stopped

	// The workers last: every answer in flight has finished by now, and the
	// runtimes they hold are the largest thing the server keeps.
	if routed, ok := s.handler.(*Mux); ok {
		routed.closeWorkers()
	}
}

// Close stops the server at once and returns the error shutdown() swallows.
func (s *Server) Close() error {
	server, stopped := s.take()
	if server == nil {
		return nil
	}
	err := server.Close()
	<-stopped
	if err != nil {
		return fmt.Errorf("HTTP\\Server::close: %w", err)
	}
	return nil
}

// addr answers the address the server bound, empty until it has listened.
func (s *Server) Addr() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bound
}

// take claims the running server so shutdown and close stop it once.
func (s *Server) take() (*nethttp.Server, chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	server, stopped := s.server, s.stopped
	s.server, s.stopped, s.bound = nil, nil, ""
	return server, stopped
}
