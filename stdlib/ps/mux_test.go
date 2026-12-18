package ps_test

import (
	"context"
	"fmt"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	phphttp "github.com/titpetric/phpscript/stdlib/ps"
)

func serveScript(t *testing.T, src string) (*runner.Runtime, nethttp.Handler) {
	t.Helper()
	_, rt, handler := serveScriptAll(t, src)
	return rt, handler
}

func serveScriptOutput(t *testing.T, src string) (*strings.Builder, nethttp.Handler) {
	t.Helper()
	out, _, handler := serveScriptAll(t, src)
	return out, handler
}

func serveScriptAll(t *testing.T, src string) (*strings.Builder, *runner.Runtime, nethttp.Handler) {
	t.Helper()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	program, err := rt.Load(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v (output %q)", err, out.String())
	}

	value, ok := rt.Const("MUX")
	if !ok {
		t.Fatal("the script defined no MUX constant")
	}
	handler, ok := value.(nethttp.Handler)
	if !ok {
		t.Fatalf("MUX is %T, want an nethttp.Handler", value)
	}
	return &out, rt, handler
}

func TestMuxUnroutedIsNotFound(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
$mux = new HTTP\Mux();
$mux->handle("GET /hello", function ($w, $r) { $w->write("hi"); });
define("MUX", $mux);
`)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/nothing", nil))
	if response.Code != nethttp.StatusNotFound {
		t.Errorf("status = %d, want %d", response.Code, nethttp.StatusNotFound)
	}
}

func TestMuxHeaderStagesTheResponse(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
$mux = new HTTP\Mux();
$mux->handle("GET /", function ($w, $r) {
	header("X-Staged: yes");
	header("HTTP/1.1 418 Teapot");
	echo "short and stout";
});
define("MUX", $mux);
`)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/", nil))
	if response.Code != nethttp.StatusTeapot {
		t.Errorf("status = %d, want %d", response.Code, nethttp.StatusTeapot)
	}
	if got := response.Header().Get("X-Staged"); got != "yes" {
		t.Errorf("X-Staged = %q, want %q", got, "yes")
	}
	if got := response.Body.String(); got != "short and stout" {
		t.Errorf("body = %q", got)
	}
}

func TestMuxHandlerThrowIsOneRequestsProblem(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
$mux = new HTTP\Mux();
$mux->handle("GET /boom", function ($w, $r) { throw new Exception("detonated"); });
$mux->handle("GET /fine", function ($w, $r) { $w->write("still here"); });
define("MUX", $mux);
`)

	boom := httptest.NewRecorder()
	handler.ServeHTTP(boom, httptest.NewRequest(nethttp.MethodGet, "/boom", nil))
	if boom.Code != nethttp.StatusInternalServerError {
		t.Errorf("status = %d, want %d", boom.Code, nethttp.StatusInternalServerError)
	}

	fine := httptest.NewRecorder()
	handler.ServeHTTP(fine, httptest.NewRequest(nethttp.MethodGet, "/fine", nil))
	if got := fine.Body.String(); got != "still here" {
		t.Errorf("the next request answered %q, want %q", got, "still here")
	}
}

func TestMuxEchoThenThrowKeepsTheBody(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
$mux = new HTTP\Mux();
$mux->handle("GET /half", function ($w, $r) {
	echo "half a document";
	throw new Exception("detonated");
});
define("MUX", $mux);
`)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/half", nil))
	if response.Code != nethttp.StatusOK {
		t.Errorf("status = %d, want the 200 the echo already sent", response.Code)
	}
	if got := response.Body.String(); got != "half a document" {
		t.Errorf("body = %q, want the truncated body and nothing appended", got)
	}
}

func TestMuxHandlerSeesItsOwnConnection(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	reported := make(chan string, 4)
	rt.RegisterFunc("report", func(what string) { reported <- what })

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /slow", function ($w, $r) {
	// Without this the handler stops on the statement after the client goes.
	ignore_user_abort(true);
	report("started");
	$ticks = 0;
	while ($ticks < 200) {
		usleep(5000);
		$ticks++;
		if (connection_aborted()) {
			report("noticed and stopped");
			return;
		}
	}
	report("never noticed");
});
define("MUX", $mux);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	value, _ := rt.Const("MUX")
	handler := value.(nethttp.Handler)

	leaving, disconnect := context.WithCancel(context.Background())
	request := httptest.NewRequest(nethttp.MethodGet, "/slow", nil).WithContext(leaving)

	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}()

	select {
	case got := <-reported:
		if got != "started" {
			t.Fatalf("handler reported %q before its loop", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never started")
	}
	disconnect()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler did not notice the client leaving")
	}

	select {
	case got := <-reported:
		if got != "noticed and stopped" {
			t.Errorf("handler reported %q, want it to have noticed", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("the handler reported nothing")
	}
}

type muxValueKey struct{}

func TestMuxBindingObservesDisconnect(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	reported := make(chan string, 4)
	entered := make(chan struct{}, 1)
	rt.RegisterFunc("report", func(what string) { reported <- what })
	rt.RegisterFunc("wait_for_client", func(ctx context.Context) string {
		entered <- struct{}{}
		select {
		case <-ctx.Done():
			return "client gone"
		case <-time.After(5 * time.Second):
			return "timed out"
		}
	})

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /wait", function ($w, $r) {
	report(wait_for_client());
});
define("MUX", $mux);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	value, _ := rt.Const("MUX")
	handler := value.(nethttp.Handler)

	leaving, disconnect := context.WithCancel(context.Background())
	request := httptest.NewRequest(nethttp.MethodGet, "/wait", nil).WithContext(leaving)

	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}()

	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never entered the binding")
	}
	disconnect()

	select {
	case got := <-reported:
		if got != "client gone" {
			t.Errorf("binding reported %q, want the disconnect observed", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("the binding reported nothing")
	}
	<-done
}

func TestMuxIgnoreUserAbortKeepsBindingWork(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	reported := make(chan string, 4)
	entered := make(chan struct{}, 1)
	rt.RegisterFunc("report", func(what string) { reported <- what })
	rt.RegisterFunc("finish_work", func(ctx context.Context) string {
		entered <- struct{}{}
		select {
		case <-ctx.Done():
			return "cancelled"
		case <-time.After(20 * time.Millisecond):
			return "finished"
		}
	})

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /work", function ($w, $r) {
	ignore_user_abort(true);
	report(finish_work());
});
define("MUX", $mux);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	value, _ := rt.Const("MUX")
	handler := value.(nethttp.Handler)

	leaving, disconnect := context.WithCancel(context.Background())
	request := httptest.NewRequest(nethttp.MethodGet, "/work", nil).WithContext(leaving)

	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(httptest.NewRecorder(), request)
	}()

	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never entered the binding")
	}
	disconnect()

	select {
	case got := <-reported:
		if got != "finished" {
			t.Errorf("binding reported %q, want the work finished", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("the binding reported nothing")
	}
	<-done
}

func TestMuxMiddlewareValueReachesBindings(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	rt.RegisterFunc("middleware_value", func(ctx context.Context) string {
		value, _ := ctx.Value(muxValueKey{}).(string)
		return value
	})

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /tenant", function ($w, $r) {
	$w->write(middleware_value());
});
define("MUX", $mux);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	value, _ := rt.Const("MUX")
	mux := value.(nethttp.Handler)

	wrapped := nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), muxValueKey{}, "tenant-42")))
	})

	response := httptest.NewRecorder()
	wrapped.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/tenant", nil))
	if got := response.Body.String(); got != "tenant-42" {
		t.Errorf("body = %q, want the middleware value read by the binding", got)
	}
}

func TestMuxSkipsADeadConnection(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	var ran atomic.Bool
	rt.RegisterFunc("mark_ran", func() { ran.Store(true) })

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /work", function ($w, $r) { mark_ran(); $w->write("answered"); });
define("MUX", $mux);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	value, _ := rt.Const("MUX")
	handler := value.(nethttp.Handler)

	gone, disconnect := context.WithCancel(context.Background())
	disconnect()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/work", nil).WithContext(gone))

	if ran.Load() {
		t.Error("the handler ran for a client that had already gone")
	}
	if got := response.Body.String(); got != "" {
		t.Errorf("body = %q, want nothing written", got)
	}
}

func TestServerListensAndStops(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	addr := make(chan string, 1)
	rt.RegisterFunc("publish_addr", func(bound string) { addr <- bound })

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /ping", function ($w, $r) { $w->write("pong"); });

$server = new HTTP\Server("127.0.0.1:0", $mux);
publish_addr($server->listen());
define("SERVER", $server);
`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}

	bound := <-addr
	if bound == "" {
		t.Fatal("listen answered no address")
	}

	response, err := nethttp.Get("http://" + bound + "/ping")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	body, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if string(body) != "pong" {
		t.Errorf("body = %q, want %q", body, "pong")
	}

	stop, err := rt.Load(`<?php $server = SERVER; $server->shutdown();`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(stop); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	if response, err := nethttp.Get("http://" + bound + "/ping"); err == nil {
		_ = response.Body.Close()
		t.Error("the server was still answering after its shutdown callback ran")
	}
}

func formRequest(target, body string) *nethttp.Request {
	request := httptest.NewRequest(nethttp.MethodPost, target, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

func TestTwoMuxesShareOneRuntimeSafely(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	program, err := rt.Load(`<?php
$a = new HTTP\Mux();
$a->handle("GET /a", function ($w, $r) {
	$total = 0;
	for ($i = 0; $i < 60; $i++) { $total += strlen("abc") * $i; }
	$w->write("a:" . $total);
});

$b = new HTTP\Mux();
$b->handle("GET /b", function ($w, $r) {
	$parts = array();
	for ($i = 0; $i < 60; $i++) { $parts[] = strtoupper("x" . $i); }
	$w->write("b:" . count($parts));
});

define("A", $a);
define("B", $b);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}

	first, _ := rt.Const("A")
	second, _ := rt.Const("B")
	muxes := []struct {
		handler nethttp.Handler
		path    string
		want    string
	}{
		{first.(nethttp.Handler), "/a", "a:5310"},
		{second.(nethttp.Handler), "/b", "b:60"},
	}

	var wg sync.WaitGroup
	var bad atomic.Int64
	for _, mux := range muxes {
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 25 {
					response := httptest.NewRecorder()
					mux.handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, mux.path, nil))
					if response.Body.String() != mux.want {
						bad.Add(1)
					}
				}
			}()
		}
	}
	wg.Wait()

	if got := bad.Load(); got != 0 {
		t.Errorf("wrong answers = %d, want 0", got)
	}
}

func TestScriptDoesNotRaceItsOwnHandlers(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	addr := make(chan string, 1)
	rt.RegisterFunc("publish_addr", func(bound string) { addr <- bound })

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /ping", function ($w, $r) {
	$total = 0;
	for ($i = 0; $i < 40; $i++) { $total += $i; }
	$w->write("pong:" . $total);
});

$server = new HTTP\Server("127.0.0.1:0", $mux);
$bound = $server->listen();
publish_addr($bound);

// Work between listen() and wait(), the window the script's own goroutine
// interprets in while handlers are answering.
$noise = 0;
for ($i = 0; $i < 4000; $i++) { $noise += strlen("abcdef") + $i; }

publish_noise($noise);
define("SERVER", $server);
`)
	if err != nil {
		t.Fatal(err)
	}

	noise := make(chan int64, 1)
	rt.RegisterFunc("publish_noise", func(total int64) { noise <- total })

	var wg sync.WaitGroup
	var bad atomic.Int64
	wg.Add(1)
	go func() {
		defer wg.Done()
		bound := <-addr
		var inner sync.WaitGroup
		for range 6 {
			inner.Add(1)
			go func() {
				defer inner.Done()
				for range 10 {
					response, err := nethttp.Get("http://" + bound + "/ping")
					if err != nil {
						continue
					}
					body, _ := io.ReadAll(response.Body)
					_ = response.Body.Close()
					if string(body) != "pong:780" {
						bad.Add(1)
					}
				}
			}()
		}
		inner.Wait()
	}()

	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	wg.Wait()

	if got := <-noise; got != 8022000 {
		t.Errorf("the script's own arithmetic came out %d, want 8022000", got)
	}
	if got := bad.Load(); got != 0 {
		t.Errorf("wrong handler answers = %d, want 0", got)
	}

	stop, _ := rt.Load(`<?php $s = SERVER; $s->shutdown();`)
	_ = rt.Run(stop)
}

func TestMuxTakesAHandlerFromAProperty(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
class Site {
	public $greeting;
	public $hello;

	public function boot() {
		$this->greeting = "hei";
		$this->hello = function ($w, $r) {
			$w->write($this->greeting . " " . $r->url->query()->get("name"));
		};
	}
}

$site = new Site;
$site->boot();

$mux = new HTTP\Mux();
$mux->handle("GET /hello", $site->hello);
define("MUX", $mux);
`)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/hello?name=tit", nil))
	if response.Code != nethttp.StatusOK {
		t.Fatalf("status = %d, body = %q", response.Code, response.Body.String())
	}
	if got := response.Body.String(); got != "hei tit" {
		t.Errorf("body = %q, want %q", got, "hei tit")
	}
}

func TestMuxTakesABoundMethod(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
class Site {
	public function mount($mux) {
		$mux->handle("GET /hello", $this->hello);
		$mux->handle("GET /users/{id}", $this->showUser);
	}

	public function hello($w, $r) {
		$w->write("hei " . $r->url->query()->get("name"));
	}

	public function showUser($w, $r) {
		$w->write("user " . $r->path_value("id"));
	}
}

$mux = new HTTP\Mux();
(new Site)->mount($mux);
define("MUX", $mux);
`)

	for _, want := range []struct{ path, body string }{
		{"/hello?name=tit", "hei tit"},
		{"/users/42", "user 42"},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, want.path, nil))
		if response.Code != nethttp.StatusOK {
			t.Fatalf("GET %s: status = %d, body = %q", want.path, response.Code, response.Body.String())
		}
		if got := response.Body.String(); got != want.body {
			t.Errorf("GET %s: body = %q, want %q", want.path, got, want.body)
		}
	}
}

func TestMuxTakesAStaticMethodAndAnInvokable(t *testing.T) {
	t.Parallel()
	_, handler := serveScript(t, `<?php
class Site {
	static function hello($w, $r) {
		$w->write("hei " . $r->url->query()->get("name"));
	}
}

class Greeter {
	public $greeting = "moi";

	public function __invoke($w, $r) {
		$w->write($this->greeting . " " . $r->url->query()->get("name"));
	}
}

function handle_root($w, $r) {
	$w->write("root " . $r->url->query()->get("name"));
}

$mux = new HTTP\Mux();
$mux->handle("GET /hello", "Site::hello");
$mux->handle("GET /greet", new Greeter);
// The first-class spellings arrive as a Closure and the router takes the form
// php itself writes for each of the three it accepts by name.
$mux->handle("GET /static", Site::hello(...));
$mux->handle("GET /bound", (new Greeter)(...));
$mux->handle("GET /named", handle_root(...));
define("MUX", $mux);
`)

	for _, want := range []struct{ path, body string }{
		{"/hello?name=tit", "hei tit"},
		{"/greet?name=tit", "moi tit"},
		{"/static?name=tit", "hei tit"},
		{"/bound?name=tit", "moi tit"},
		{"/named?name=tit", "root tit"},
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, want.path, nil))
		if response.Code != nethttp.StatusOK {
			t.Fatalf("GET %s: status = %d, body = %q", want.path, response.Code, response.Body.String())
		}
		if got := response.Body.String(); got != want.body {
			t.Errorf("GET %s: body = %q, want %q", want.path, got, want.body)
		}
	}
}

func TestMuxRefusesAnArrayCallable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		handler string
		want    string
	}{
		{
			name:    "array with an object",
			handler: `array($site, "hello")`,
			want:    `the array($object, "method") spelling is not a handler here`,
		},
		{
			name:    "array with a class name",
			handler: `array("Site", "hello")`,
			want:    `the array($object, "method") spelling is not a handler here`,
		},
		{
			name:    "an int is no spelling at all",
			handler: `42`,
			want:    "a callable is a closure, an object with __invoke",
		},
		{
			name:    "a class that declares no __invoke",
			handler: `new Site`,
			want:    "a callable is a closure, an object with __invoke",
		},
		{
			name:    "a method the class does not declare",
			handler: `"Site::missing"`,
			want:    "the class declares no method of that name",
		},
		{
			name:    "a class that is not declared",
			handler: `"Missing::hello"`,
			want:    "no class of that name is declared",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out strings.Builder
			rt := testutil.Runtime(t, &out, runner.Options{})
			stdlib.Register(rt)

			program, err := rt.Load(`<?php
class Site {
	public function hello($w, $r) { $w->write("hi"); }
}
$site = new Site;
$mux = new HTTP\Mux();
$mux->handle("GET /hello", ` + test.handler + `);
`)
			if err != nil {
				t.Fatal(err)
			}
			if err = rt.Run(program); err == nil {
				t.Fatalf("%s was accepted as a handler", test.handler)
			}
			if !strings.Contains(err.Error(), test.want) {
				t.Errorf("error %q does not contain %q", err, test.want)
			}
		})
	}
}

func TestMuxRefusesAHandlerBehindMiddleware(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->use(function ($next) {
	return function ($w, $r) use ($next) { $next($w, $r); };
});
$mux->handle("GET /hello", 42);
`)
	if err != nil {
		t.Fatal(err)
	}
	err = rt.Run(program)
	if err == nil {
		t.Fatal("an int was accepted as a handler behind a middleware")
	}
	if want := "a callable is a closure, an object with __invoke"; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q does not contain %q", err, want)
	}
}

func TestMuxQueuesBeyondItsWorkers(t *testing.T) {
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /slow", function ($w, $r) {
	usleep(20000);
	$w->write("done");
});
define("MUX", $mux);
`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	value, _ := rt.Const("MUX")
	handler := value.(nethttp.Handler)

	mux, ok := value.(*phphttp.Mux)
	if !ok {
		t.Fatalf("MUX is %T, want *Mux", value)
	}
	mux.UsePoolForTest(runner.NewPool(rt, 2, 64, nil))

	const requests = 6
	started := time.Now()

	var wg sync.WaitGroup
	var bad atomic.Int64
	for range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/slow", nil))
			if response.Body.String() != "done" {
				bad.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := bad.Load(); got != 0 {
		t.Fatalf("failed requests = %d", got)
	}
	elapsed := time.Since(started)
	if elapsed > 200*time.Millisecond {
		t.Errorf("%d requests took %s, which is one at a time", requests, elapsed)
	}
}

var reentrySpellings = []struct {
	name  string
	route string
}{
	{"captured callable", `$mux->handle("GET /x", wrap($site->index));`},
	{"captured closure", `$mux->handle("GET /x", function ($w, $r) use ($echo) { $echo($w, $r); });`},
	{"nested captures", `$mux->handle("GET /x", wrap(wrap($site->index)));`},
	{"property holding a closure", `$mux->handle("GET /x", function ($w, $r) use ($site) { ($site->boxed)($w, $r); });`},
	{"array element holding a closure", `$mux->handle("GET /x", function ($w, $r) use ($site) { ($site->bag["one"])($w, $r); });`},
	{"bound method off a shared object", `$mux->handle("GET /x", $site->index);`},
	{"call_user_func", `$mux->handle("GET /x", function ($w, $r) use ($echo) { call_user_func($echo, $w, $r); });`},
	{"call_user_func_array", `$mux->handle("GET /x", function ($w, $r) use ($echo) { call_user_func_array($echo, array($w, $r)); });`},
	{"usort comparator", `$mux->handle("GET /x", function ($w, $r) use ($cmp) { $a = array(2, 1); usort($a, $cmp); });`},
	{"array_map", `$mux->handle("GET /x", function ($w, $r) use ($site) { array_map($site->twice, array(1)); });`},
	{"array_filter", `$mux->handle("GET /x", function ($w, $r) use ($keep) { array_filter(array(1), $keep); });`},
	{"array_reduce", `$mux->handle("GET /x", function ($w, $r) use ($add) { array_reduce(array(1), $add, 0); });`},
	{"preg_replace_callback", `$mux->handle("GET /x", function ($w, $r) use ($site) { preg_replace_callback('/\d/', $site->digit, "a1"); });`},
	{"shutdown callback", `$mux->handle("GET /x", function ($w, $r) use ($echo) { register_shutdown_function($echo); $echo($w, $r); });`},
	{"autoloader", `$mux->handle("GET /x", function ($w, $r) { class_exists("Missing"); });`},
}

func reentryScript(route string) string {
	return `<?php
class Site {
	public $boxed;
	public $twice;
	public $digit;
	public $bag;
	function boot() {
		$this->boxed = function ($w, $r) { echo "inner\n"; };
		$this->twice = function ($n) { echo "inner\n"; return $n * 2; };
		$this->digit = function ($m) { echo "inner\n"; return "<" . $m[0] . ">"; };
		$this->bag = array("one" => function ($w, $r) { echo "inner\n"; });
	}
	function index($w, $r) { echo "inner\n"; }
}
function wrap($next) {
	return function ($w, $r) use ($next) { $next($w, $r); };
}
$site = new Site;
$site->boot();
$echo = function ($w, $r) { echo "inner\n"; };
// An autoloader is script state a fork carries, because it is how a name becomes
// a declaration. A worker that is the first to name a class has to be able to
// load it, and the loading has to happen on the worker.
spl_autoload_register(function ($class) { echo "inner\n"; });
$cmp = function ($a, $b) { echo "inner\n"; return $a - $b; };
$keep = function ($n) { echo "inner\n"; return true; };
$add = function ($carry, $n) { echo "inner\n"; return $carry + $n; };
$mux = new HTTP\Mux();
` + route + `
define("MUX", $mux);
`
}

func TestReentryAnswersOnTheWorker(t *testing.T) {
	t.Parallel()
	for _, spelling := range reentrySpellings {
		t.Run(spelling.name, func(t *testing.T) {
			out, handler := serveScriptOutput(t, reentryScript(spelling.route))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/x", nil))

			if got := response.Body.String(); !strings.Contains(got, "inner") {
				t.Errorf("response = %q, want the echo of the callable the handler called", got)
			}
			if got := out.String(); got != "" {
				t.Errorf("the parent runtime wrote %q; the call ran on the runtime that built the value", got)
			}
		})
	}
}

func TestReentryIsNotARace(t *testing.T) {
	t.Parallel()
	for _, spelling := range reentrySpellings {
		t.Run(spelling.name, func(t *testing.T) {
			_, handler := serveScriptOutput(t, reentryScript(spelling.route))
			var wg sync.WaitGroup
			for i := range 16 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					response := httptest.NewRecorder()
					handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet,
						fmt.Sprintf("/x?n=%d", i), nil))
				}()
			}
			wg.Wait()
		})
	}
}

func groupHandler(t *testing.T) nethttp.Handler {
	t.Helper()
	src, err := os.ReadFile("http/testdata/group.php")
	if err != nil {
		t.Fatal(err)
	}
	_, handler := serveScript(t, string(src))
	return handler
}

func TestMux_Use(t *testing.T) {
	t.Parallel()
	response := httptest.NewRecorder()
	groupHandler(t).ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/after", nil))
	if got := response.Body.String(); got != "outer>after" {
		t.Errorf("/after = %q, want outer>after", got)
	}
}

func TestMux_Group(t *testing.T) {
	t.Parallel()
	handler := groupHandler(t)
	for path, want := range map[string]string{
		"/open":    "open",
		"/grouped": "outer>inner>grouped",
	} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, path, nil))
		if got := response.Body.String(); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}

func TestMux_Mounted(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	routes := map[string]nethttp.Handler{}
	mux := phphttp.NewMountedMux(rt, func(pattern string, handler nethttp.Handler) error {
		routes[pattern] = handler
		return nil
	})
	rt.RegisterFunc("mounted", func() *phphttp.Mux { return mux })

	src, err := os.ReadFile("http/testdata/mounted.php")
	if err != nil {
		t.Fatal(err)
	}
	program, err := rt.Load(string(src))
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{"GET /open", "GET /grouped"} {
		if routes[pattern] == nil {
			t.Errorf("%s was not mounted, got %v", pattern, routes)
		}
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/open", nil))
	if response.Code != nethttp.StatusNotFound {
		t.Errorf("the mounted mux served /open itself: %d", response.Code)
	}
}

func TestMuxHandlerAutoloadsClass(t *testing.T) {
	files := fstest.MapFS{
		"ext/autoload.json": {Data: []byte(`{"roots":["app"],"classes":{"app\\greeter":"app/Greeter.php"}}`)},
		"app/Greeter.php": {Data: []byte(`<?php
namespace App;
class Greeter { public function hello() { return "hi"; } }
`)},
	}
	rt := testutil.Runtime(t, io.Discard, runner.Options{RootFS: files})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	program, err := rt.Load(`<?php
$mux = new HTTP\Mux();
$mux->handle("GET /greet", function (\HTTP\ResponseWriter $w, \HTTP\Request $r) {
	$greeter = new App\Greeter();
	$w->write($greeter->hello());
});
define("MUX", $mux);
`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	value, ok := rt.Const("MUX")
	if !ok {
		t.Fatal("the script defined no MUX constant")
	}
	handler, ok := value.(nethttp.Handler)
	if !ok {
		t.Fatalf("MUX is %T, want an nethttp.Handler", value)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(nethttp.MethodGet, "/greet", nil))
	if response.Code != nethttp.StatusOK || response.Body.String() != "hi" {
		t.Errorf("GET /greet = %d %q, want 200 hi", response.Code, response.Body.String())
	}
}
