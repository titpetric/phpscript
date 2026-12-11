package runner_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

var benchLookupTree = fstest.MapFS{
	"handler.php": {Data: []byte(`<?php
namespace App\Handler;

function main(\HTTP\Request $r) {
	return $r->method . " " . $r->url->path;
}
`)},
	"entrypoint.php": {Data: []byte(`<?php
echo $_SERVER["REQUEST_METHOD"], " ", $_SERVER["REQUEST_URI"];
`)},
}

var lookupBenchmarkSink int

func BenchmarkLookup(b *testing.B) {
	includes := runner.NewIncludeCache()
	exprs := runner.NewExprCache()
	if cached := (runner.Precompiler{Root: benchLookupTree, Includes: includes}).Run(); cached != len(benchLookupTree) {
		b.Fatalf("precompiled %d files, want %d", cached, len(benchLookupTree))
	}

	newRuntime := func(tb testing.TB, w io.Writer) *runner.Runtime {
		rt := testutil.Runtime(tb, w, runner.Options{RootFS: benchLookupTree, Precompile: true})
		stdlib.Register(rt)
		rt.SetIncludeCache(includes)
		rt.SetExprCache(exprs)
		return rt
	}

	request := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	const want = "GET /users/42"

	b.Run("bind", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			rt := newRuntime(b, io.Discard)
			if _, err := runner.Lookup[func(*http.Request) string](rt, "App\\Handler\\main"); err != nil {
				b.Error(err)
				return
			}
			for pb.Next() {
				if _, err := runner.Lookup[func(*http.Request) string](rt, "App\\Handler\\main"); err != nil {
					b.Error(err)
					return
				}
			}
		})
	})

	b.Run("invoke", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			handle, err := runner.Lookup[func(*http.Request) string](newRuntime(b, io.Discard), "App\\Handler\\main")
			if err != nil {
				b.Error(err)
				return
			}
			for pb.Next() {
				lookupBenchmarkSink = len(handle(request))
			}
		})
	})

	b.Run("callable", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			rt := newRuntime(b, io.Discard)
			if _, err := runner.Lookup[func(*http.Request) string](rt, "App\\Handler\\main"); err != nil {
				b.Error(err)
				return
			}
			call, ok := rt.Callable("App\\Handler\\main")
			if !ok {
				b.Error("App\\Handler\\main is not callable")
				return
			}
			for pb.Next() {
				value, err := call(request)
				if err != nil {
					b.Error(err)
					return
				}
				lookupBenchmarkSink = len(value.(string))
			}
		})
	})

	b.Run("runtime", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				lookupBenchmarkSink = len(newRuntime(b, io.Discard).Env)
			}
		})
	})

	b.Run("request", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				var out responseBuffer
				rt := newRuntime(b, &out)
				rt.SetContext(request.Context())
				runner.FromRequest(request).Register(rt)

				program, err := rt.LoadFile("entrypoint.php")
				if err == nil {
					err = rt.Run(program)
				}
				if err != nil {
					b.Error(err)
					return
				}
				lookupBenchmarkSink = out.n
			}
		})
	})

	verify := func(name, got string) {
		if got != want {
			b.Fatalf("%s produced %q, want %q", name, got, want)
		}
	}
	handle, err := runner.Lookup[func(*http.Request) string](newRuntime(b, io.Discard), "App\\Handler\\main")
	if err != nil {
		b.Fatal(err)
	}
	verify("invoke", handle(request))

	var out responseBuffer
	entrypoint := newRuntime(b, &out)
	runner.FromRequest(request).Register(entrypoint)
	program, err := entrypoint.LoadFile("entrypoint.php")
	if err == nil {
		err = entrypoint.Run(program)
	}
	if err != nil {
		b.Fatal(err)
	}
	verify("request", out.text)
}

type responseBuffer struct {
	n    int
	text string
}

func (r *responseBuffer) Write(p []byte) (int, error) {
	r.n += len(p)
	r.text += string(p)
	return len(p), nil
}

func BenchmarkLookupTreeSize(b *testing.B) {
	for _, files := range []int{2, 50, 200, 800} {
		b.Run(fmt.Sprintf("files=%d", files), func(b *testing.B) {
			tree := fstest.MapFS{}
			for i := range files {
				tree[fmt.Sprintf("pkg%03d/handlers.php", i)] = &fstest.MapFile{Data: fmt.Appendf(nil, `<?php
namespace App\Pkg%03d;

function handle($r) { return "pkg%03d"; }
function helper_a() { return 1; }
function helper_b() { return 2; }
`, i, i)}
			}

			includes := runner.NewIncludeCache()
			runner.Precompiler{Root: tree, Includes: includes}.Run()
			rt := testutil.Runtime(b, io.Discard, runner.Options{RootFS: tree, Precompile: true})
			rt.SetIncludeCache(includes)

			name := fmt.Sprintf(`App\Pkg%03d\handle`, files-1)
			if _, err := runner.Lookup[func(*http.Request) string](rt, name); err != nil {
				b.Fatal(err)
			}

			b.ReportAllocs()
			var bound func(*http.Request) string
			for b.Loop() {
				handle, err := runner.Lookup[func(*http.Request) string](rt, name)
				if err != nil {
					b.Fatal(err)
				}
				bound = handle
			}
			if bound == nil {
				b.Fatal("nothing was bound")
			}
		})
	}
}

var lookupHandlerTree = fstest.MapFS{"h.php": {Data: []byte(`<?php
namespace App;
function index($w, $r) {
	$w->header()->set("Content-Type", "text/plain");
	$w->write("hello from " . $r->url->path);
}
`)}}

func BenchmarkLookupHandler(b *testing.B) {
	includes := runner.NewIncludeCache()
	exprs := runner.NewExprCache()
	runner.Precompiler{Root: lookupHandlerTree, Includes: includes}.Run()

	newRuntime := func(tb testing.TB) *runner.Runtime {
		rt := testutil.Runtime(tb, io.Discard, runner.Options{RootFS: lookupHandlerTree, Precompile: true})
		stdlib.Register(rt)
		rt.SetIncludeCache(includes)
		rt.SetExprCache(exprs)
		return rt
	}

	goHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("hello from " + r.URL.Path))
	})

	fresh := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, err := runner.Lookup[http.HandlerFunc](newRuntime(b), `App\index`)
		if err != nil {
			b.Error(err)
			return
		}
		h(w, r)
	})

	pool := sync.Pool{New: func() any {
		rt := newRuntime(b)
		h, err := runner.Lookup[http.HandlerFunc](rt, `App\index`)
		if err != nil {
			panic(err)
		}
		return h
	}}
	pooled := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := pool.Get().(http.HandlerFunc)
		defer pool.Put(h)
		h(w, r)
	})

	rtPool := sync.Pool{New: func() any { return newRuntime(b) }}
	reset := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rt := rtPool.Get().(*runner.Runtime)
		defer rtPool.Put(rt)
		rt.ResetSession(io.Discard, nil)
		h, err := runner.Lookup[http.HandlerFunc](rt, `App\index`)
		if err != nil {
			b.Error(err)
			return
		}
		h(w, r)
	})

	request := httptest.NewRequest(http.MethodGet, "/greet", nil)
	for _, bm := range []struct {
		name string
		h    http.Handler
	}{{"go", goHandler}, {"pooled", pooled}, {"pooled_reset", reset}, {"fresh", fresh}} {
		b.Run(bm.name, func(b *testing.B) {
			check := httptest.NewRecorder()
			bm.h.ServeHTTP(check, request)
			if got := check.Body.String(); got != "hello from /greet" {
				b.Fatalf("body = %q", got)
			}
			b.ReportAllocs()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					bm.h.ServeHTTP(httptest.NewRecorder(), request)
				}
			})
		})
	}
}
