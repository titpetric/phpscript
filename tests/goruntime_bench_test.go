package tests_test

import (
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
)

const goServerDriver = `<?php
import "net/http";

bench_mux((new Server)->mount());
`

var goServerRoutes = []struct {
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

func BenchmarkGoRuntimeServerRoute(b *testing.B) {
	handler := newGoServerHandler(b)

	for _, route := range goServerRoutes {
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

func newGoServerHandler(b *testing.B) http.Handler {
	b.Helper()

	source, err := os.ReadFile("../testdata/phpscript-go-runtime-server/server.php")
	if err != nil {
		b.Fatal(err)
	}
	program, err := parser.Parse(string(source))
	if err != nil {
		b.Fatal(err)
	}
	driver, err := parser.Parse(goServerDriver)
	if err != nil {
		b.Fatal(err)
	}

	mounted := &model.Program{Namespace: program.Namespace}
	for _, stmt := range program.Stmts {
		switch stmt.(type) {
		case *model.Use, *model.ClassDecl:
			mounted.Stmts = append(mounted.Stmts, stmt)
		}
	}
	mounted.Stmts = append(mounted.Stmts, driver.Stmts...)

	var routed http.Handler
	rt := testutil.Runtime(b, io.Discard, runner.Options{Runtime: runner.RuntimeGo})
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
	return routed
}
