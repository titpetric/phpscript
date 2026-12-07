//go:build ignore

// testserver.go is testserver.php written in Go, route for route, and one load
// generator drives both and the difference reads off directly.
//
// The work is the same: the same patterns on the same net/http router, the same
// JSON objects encoded with the same encoder, the same reply bodies. What it
// does not have is a VM, and that absence is the whole of what the comparison
// measures.
//
// TESTSERVER_WORKERS bounds how many requests the server answers at once, the
// way the PHP server's worker count does. Go needs no such bound - net/http
// answers each request on a goroutine and the scheduler takes it from there -
// so leaving it unset bounds nothing, which is the Go server anyone would
// actually write. Set, it becomes a semaphore of that depth, and a side by side
// against a bounded PHP server compares the same arrangement on both sides.
//
//	go run testdata/goserver/main.go testdata/goserver/handlers.go
//	TESTSERVER_ADDR=127.0.0.1:0 TESTSERVER_WORKERS=5 go run testdata/goserver/main.go testdata/goserver/handlers.go
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"strconv"
	"syscall"
	"time"
)

type config struct {
	addr    string
	workers int
	limit   time.Duration
}

func readConfig() config {
	addr := os.Getenv("TESTSERVER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8099"
	}
	workers, _ := strconv.Atoi(os.Getenv("TESTSERVER_WORKERS"))
	return config{addr: addr, workers: workers, limit: readLimit(os.Getenv("TESTSERVER_LIMIT"))}
}

// readLimit reads TESTSERVER_LIMIT as a duration or as the bare seconds
// scripts/bench-http.sh passes.
//
// Reading it as seconds alone leaves `600s` parsing to nothing and the server
// holding the ten-second default, and it stops listening part-way through a
// sweep and every route after the first measures an empty column. The phpscript
// side takes either spelling, and the two servers have to agree.
func readLimit(value string) time.Duration {
	if value == "" {
		return 10 * time.Second
	}
	if d, err := time.ParseDuration(value); err == nil && d > 0 {
		return d
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return 10 * time.Second
}

// bounded caps how many requests the server answers at once, and a run stands
// beside a PHP server holding the same number of workers.
func bounded(next http.Handler, workers int) http.Handler {
	if workers < 1 {
		return next
	}
	slots := make(chan struct{}, workers)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-r.Context().Done():
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	cfg := readConfig()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, cfg.limit)
	defer cancel()

	listener, err := net.Listen("tcp", cfg.addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "listen:", err)
		os.Exit(1)
	}
	server := &http.Server{Handler: bounded(routes(), cfg.workers)}

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = server.Serve(listener)
	}()

	fmt.Printf("serving on http://%s until the time limit is up\n", listener.Addr())

	<-ctx.Done()

	grace, graceCancel := context.WithTimeout(context.Background(), time.Second)
	defer graceCancel()
	if err := server.Shutdown(grace); err != nil {
		_ = server.Close()
	}
	<-stopped
	_ = io.Discard
	writeHeapProfile()
	printMemStats()
	fmt.Println("server stopped")
}

// writeHeapProfile writes the heap profile MEMPROFILE names, when it is set.
func writeHeapProfile() {
	path := os.Getenv("MEMPROFILE")
	if path == "" {
		return
	}
	file, err := os.Create(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "memprofile:", err)
		return
	}
	defer file.Close()
	if err := pprof.WriteHeapProfile(file); err != nil {
		fmt.Fprintln(os.Stderr, "memprofile:", err)
	}
}

// printMemStats writes the runtime's totals for the process to stderr.
func printMemStats() {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	fmt.Fprintf(os.Stderr, "memstats heap_alloc=%d total_alloc=%d sys=%d mallocs=%d frees=%d num_gc=%d pause_total_ns=%d\n",
		stats.HeapAlloc, stats.TotalAlloc, stats.Sys, stats.Mallocs, stats.Frees, stats.NumGC, stats.PauseTotalNs)
}
