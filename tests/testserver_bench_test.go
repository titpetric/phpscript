package tests_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	phphttp "github.com/titpetric/phpscript/stdlib/ps"
)

const benchServerDriver = `<?php
set_time_limit(3600);
bench_mux((new Server)->mount());
`

var benchServerRoutes = []struct {
	name   string
	method string
	target string
	body   string
	want   string
}{
	{name: "hello", method: http.MethodGet, target: "/hello?name=sprint", want: "hello sprint"},
	{name: "users", method: http.MethodGet, target: "/users/42", want: `"id":"42"`},
	{name: "echo", method: http.MethodPost, target: "/echo", body: "name=sprint", want: `"name":"sprint"`},
	{name: "index", method: http.MethodGet, target: "/", want: "GET  /hello        a greeting"},
}

func BenchmarkTestServerRoute(b *testing.B) {
	handler := newTestServerHandler(b, 1, 64)

	for _, route := range benchServerRoutes {
		b.Run(route.name, func(b *testing.B) {
			request, rewind := benchServerRequest(b, route.method, route.target, route.body)

			check := httptest.NewRecorder()
			rewind()
			handler.ServeHTTP(check, request)
			if got := check.Body.String(); !strings.Contains(got, route.want) {
				b.Fatalf("%s %s: body %q does not contain %q", route.method, route.target, got, route.want)
			}

			writer := &benchServerWriter{header: make(http.Header, 4)}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				rewind()
				handler.ServeHTTP(writer, request)
			}
			b.StopTimer()
			if writer.written == 0 {
				b.Fatal("handler wrote nothing")
			}
		})
	}
}

func newTestServerHandler(b *testing.B, workers, queue int) http.Handler {
	b.Helper()

	source, err := os.ReadFile("../testdata/phpscript-http-bridge/server.php")
	if err != nil {
		b.Fatal(err)
	}
	program, err := parser.Parse(string(source))
	if err != nil {
		b.Fatal(err)
	}
	driver, err := parser.Parse(benchServerDriver)
	if err != nil {
		b.Fatal(err)
	}

	mounted := &model.Program{Namespace: program.Namespace}
	for _, stmt := range program.Stmts {
		if _, ok := stmt.(*model.ClassDecl); ok {
			mounted.Stmts = append(mounted.Stmts, stmt)
		}
	}
	if len(mounted.Stmts) == 0 {
		b.Fatal("testdata/phpscript-http-bridge/server.php declares no class")
	}
	mounted.Stmts = append(mounted.Stmts, driver.Stmts...)

	var routed http.Handler
	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)
	rt.RegisterFunc("bench_mux", func(value any) error {
		mux, ok := value.(http.Handler)
		if !ok {
			b.Errorf("mount() answered %T, which does not answer requests", value)
			return nil
		}
		routed = mux
		return nil
	})

	if err := rt.Run(mounted); err != nil {
		b.Fatal(err)
	}
	if routed == nil {
		b.Fatal("mount() handed back no router")
	}

	mux, ok := routed.(*phphttp.Mux)
	if !ok {
		b.Fatalf("mount() answered %T, not an HTTP\\Mux", routed)
	}
	mux.UsePoolForTest(runner.NewPool(rt, workers, queue, nil))
	return mux
}

func benchServerRequest(b *testing.B, method, target, body string) (*http.Request, func()) {
	b.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	b.Cleanup(cancel)

	if body == "" {
		return httptest.NewRequest(method, target, nil).WithContext(ctx), func() {}
	}
	reader := &benchServerBody{Reader: strings.NewReader(body)}
	request := httptest.NewRequest(method, target, reader.Reader).WithContext(ctx)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Body = reader
	return request, func() {
		_, _ = reader.Seek(0, io.SeekStart)
		request.Form, request.PostForm = nil, nil
	}
}

type benchServerBody struct {
	*strings.Reader
}

func (b *benchServerBody) Close() error { return nil }

type benchServerWriter struct {
	header  http.Header
	written int
}

func (w *benchServerWriter) Header() http.Header { return w.header }

func (w *benchServerWriter) WriteHeader(int) {}

func (w *benchServerWriter) Write(p []byte) (int, error) {
	w.written += len(p)
	return len(p), nil
}

func (w *benchServerWriter) WriteString(s string) (int, error) {
	w.written += len(s)
	return len(s), nil
}
