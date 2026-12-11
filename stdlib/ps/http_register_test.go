package ps_test

import (
	"context"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	http "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterHTTP(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	http.RegisterHTTP(rt)
	rt.SetContext(context.Background())

	program, err := rt.Load(`<?php
$request = new HTTP\Request("post", "https://example.invalid/users");
$client = new HTTP\Client(array("timeout" => 5));
$mux = new HTTP\Mux();
$server = new HTTP\Server("127.0.0.1:0", $mux);

echo $request->method . " " . $request->url->path . " [" . $server->addr() . "]";

try {
	new HTTP\Server("", $mux);
	echo " no error";
} catch (Throwable $e) {
	echo " " . $e->getMessage();
}
`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v (output %q)", err, out.String())
	}

	want := `POST /users [] HTTP\Server: addr is required`
	if got := out.String(); got != want {
		t.Errorf("echoed %q, want %q", got, want)
	}
}

func TestClient_Post(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/gone" {
			w.WriteHeader(nethttp.StatusNotFound)
		}
		_, _ = w.Write([]byte(r.Method + " " + r.URL.Path + " " + string(body)))
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := http.NewClient(ctx, nil)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	for _, test := range []struct {
		name   string
		path   string
		body   []string
		status int64
		want   string
	}{
		{name: "with a body", path: "/users", body: []string{`{"name":"ada"}`}, status: 200, want: `POST /users {"name":"ada"}`},
		{name: "without one", path: "/ping", status: 200, want: "POST /ping "},
		{name: "error status", path: "/gone", status: 404, want: "POST /gone "},
	} {
		t.Run(test.name, func(t *testing.T) {
			response, err := client.Post(ctx, server.URL+test.path, test.body...)
			if err != nil {
				t.Fatalf("Post: %v", err)
			}
			if got := response.Status(); got != test.status {
				t.Errorf("Status() = %d, want %d", got, test.status)
			}
			if got := response.Body(); got != test.want {
				t.Errorf("Body() = %q, want %q", got, test.want)
			}
		})
	}
}

func newMux(t *testing.T, declarations string) (*http.Mux, *strings.Builder) {
	t.Helper()

	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	program, err := rt.Load(declarations)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v (output %q)", err, out.String())
	}
	return http.NewMux(rt), &out
}

func TestNewMux(t *testing.T) {
	t.Parallel()
	mux, _ := newMux(t, `<?php`)
	if mux == nil {
		t.Fatal("NewMux returned nil")
	}

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(nethttp.MethodGet, "/nothing", nil))
	if recorder.Code != nethttp.StatusNotFound {
		t.Errorf("status = %d on a router with no routes, want %d", recorder.Code, nethttp.StatusNotFound)
	}
}

func TestMux_Handle(t *testing.T) {
	t.Parallel()
	mux, _ := newMux(t, `<?php function ping($w, $r) { $w->write("pong"); }`)

	if err := mux.Handle("GET /ping", "ping"); err != nil {
		t.Fatalf("Handle: %v", err)
	}

	if err := mux.Handle("", "ping"); err == nil {
		t.Error("Handle accepted an empty pattern")
	} else if !strings.Contains(err.Error(), "pattern is required") {
		t.Errorf("error = %v, want one naming the pattern", err)
	}

	for _, handler := range []any{"undeclared", "", nil, int64(3)} {
		err := mux.Handle("GET /other", handler)
		if err == nil {
			t.Errorf("Handle accepted %#v as a handler", handler)
			continue
		}
		if !strings.Contains(err.Error(), "GET /other") {
			t.Errorf("error = %v, want one naming the route", err)
		}
	}
}

func TestMux_ServeHTTP(t *testing.T) {
	t.Parallel()
	mux, _ := newMux(t, `<?php
function hello($w, $r) {
	$w->header()->set("X-Answered-By", "php");
	$w->write("hello " . $r->path_value("name"));
}

function boom($w, $r) {
	throw new Exception("no");
}
`)
	if err := mux.Handle("GET /hello/{name}", "hello"); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if err := mux.Handle("GET /boom", "boom"); err != nil {
		t.Fatalf("Handle: %v", err)
	}

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(nethttp.MethodGet, "/hello/ada", nil))
	if recorder.Code != nethttp.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, nethttp.StatusOK)
	}
	if got := recorder.Body.String(); got != "hello ada" {
		t.Errorf("body = %q, want %q", got, "hello ada")
	}
	if got := recorder.Header().Get("X-Answered-By"); got != "php" {
		t.Errorf("X-Answered-By = %q, want php", got)
	}

	boom := httptest.NewRecorder()
	mux.ServeHTTP(boom, httptest.NewRequest(nethttp.MethodGet, "/boom", nil))
	if boom.Code != nethttp.StatusInternalServerError {
		t.Errorf("status = %d for a handler that threw, want %d", boom.Code, nethttp.StatusInternalServerError)
	}

	wrong := httptest.NewRecorder()
	mux.ServeHTTP(wrong, httptest.NewRequest(nethttp.MethodPost, "/hello/ada", nil))
	if wrong.Code != nethttp.StatusMethodNotAllowed {
		t.Errorf("status = %d for POST on a GET route, want %d", wrong.Code, nethttp.StatusMethodNotAllowed)
	}
}

func TestInit(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	for _, class := range []string{"HTTP\\Request", "HTTP\\Client", "HTTP\\Mux"} {
		declared, err := rt.ClassExists(class, false)
		if err != nil {
			t.Fatalf("ClassExists(%s): %v", class, err)
		}
		if !declared {
			t.Errorf("%s is not declared, so RegisterHTTP did not run", class)
		}
	}
}
