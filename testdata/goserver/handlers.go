package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// routes returns the test server's router, route for route as server.php serves it.
func routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", index)
	mux.HandleFunc("GET /hello", hello)
	mux.HandleFunc("GET /users/{id}", showUser)
	mux.HandleFunc("POST /echo", echoRequest)
	mux.HandleFunc("GET /slow", slow)
	mux.HandleFunc("GET /info", info)
	return mux
}

const indexBody = "phpscript test server\n\n" +
	"GET  /             this page ('{$}' anchors it; a bare\n" +
	"                   'GET /' is a net/http subtree and would\n" +
	"                   answer for every path nothing else claimed)\n" +
	"GET  /hello        a greeting\n" +
	"GET  /users/{id}   reads a path value\n" +
	"POST /echo         reports the request it was given\n" +
	"GET  /slow         holds the connection, and notices if you leave\n" +
	"GET  /info         runtime information\n"

func index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, indexBody)
}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "world"
	}
	_, _ = io.WriteString(w, "hello "+name+"\n")
}

func showUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id":   r.PathValue("id"),
		"path": r.URL.Path,
	})
}

func echoRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"method":     r.Method,
		"path":       r.URL.Path,
		"query":      r.URL.RawQuery,
		"user_agent": r.UserAgent(),
		"name":       r.FormValue("name"),
	})
}

// slow holds the connection and notices the client leaving, as
// connection_aborted() is for on the PHP side. Here the request context says so.
func slow(w http.ResponseWriter, r *http.Request) {
	ticks := 0
	for ticks < 20 {
		select {
		case <-time.After(100 * time.Millisecond):
		case <-r.Context().Done():
		}
		ticks++
		if r.Context().Err() != nil {
			break
		}
	}
	if r.Context().Err() != nil {
		fmt.Fprintf(os.Stderr, "aborted after %d ticks, response skipped\n", ticks)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "waited %d ticks, still connected\n", ticks)
}

func info(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	fmt.Fprintf(w, "# go\n\nRuntime => net/http\nGo Version => %s\n", os.Getenv("GOVERSION"))
}
