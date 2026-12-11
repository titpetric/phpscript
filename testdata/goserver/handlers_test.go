package main_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// benchRoutes are the routes the server serves, each with a body check.
var benchRoutes = []struct {
	name   string
	method string
	target string
	body   string
	want   string
}{
	{name: "hello", method: http.MethodGet, target: "/hello?name=sprint", want: "hello sprint"},
	{name: "users", method: http.MethodGet, target: "/users/42", want: `"id":"42"`},
	{name: "echo", method: http.MethodPost, target: "/echo", body: "name=sprint", want: `"name":"sprint"`},
	{name: "index", method: http.MethodGet, target: "/", want: "phpscript test server"},
}

// BenchmarkRoute answers one request per iteration through the server's own mux.
func BenchmarkRoute(b *testing.B) {
	mux := routes()
	for _, route := range benchRoutes {
		b.Run(route.name, func(b *testing.B) {
			request, rewind := benchRequest(route.method, route.target, route.body)

			check := httptest.NewRecorder()
			rewind()
			mux.ServeHTTP(check, request)
			if got := check.Body.String(); !strings.Contains(got, route.want) {
				b.Fatalf("%s %s: body %q does not contain %q", route.method, route.target, got, route.want)
			}

			writer := &discardWriter{header: make(http.Header, 4)}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				rewind()
				mux.ServeHTTP(writer, request)
			}
		})
	}
}

// benchRequest builds one request beside the function that rewinds it.
func benchRequest(method, target, body string) (*http.Request, func()) {
	if body == "" {
		return httptest.NewRequest(method, target, nil), func() {}
	}
	reader := &rewindBody{Reader: strings.NewReader(body)}
	request := httptest.NewRequest(method, target, reader.Reader)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Body = reader
	return request, func() {
		_, _ = reader.Seek(0, 0)
		request.Form, request.PostForm = nil, nil
	}
}

// rewindBody is a request body that seeks back to the start.
type rewindBody struct {
	*strings.Reader
}

// Close answers nil, as a body needs nothing released.
func (b *rewindBody) Close() error { return nil }

// discardWriter is a response writer that counts the bytes written.
type discardWriter struct {
	header  http.Header
	written int
}

// Header returns the response header.
func (w *discardWriter) Header() http.Header { return w.header }

// WriteHeader records no status.
func (w *discardWriter) WriteHeader(int) {}

// Write counts p and answers its length.
func (w *discardWriter) Write(p []byte) (int, error) {
	w.written += len(p)
	return len(p), nil
}

// WriteString counts s and answers its length.
func (w *discardWriter) WriteString(s string) (int, error) {
	w.written += len(s)
	return len(s), nil
}
