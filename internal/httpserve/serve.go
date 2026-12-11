// Package httpserve runs an http.Server until its context ends.
package httpserve

import (
	"context"
	"net"
	"net/http"
	"time"
)

const shutdownGrace = time.Second

// Serve answers on listener until ctx ends, then shuts the server down.
func Serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{Handler: handler}
	done := make(chan error, 1)
	go func() {
		done <- server.Serve(listener)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}

	grace, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if err := server.Shutdown(grace); err != nil {
		_ = server.Close()
	}
	<-done
	return nil
}
