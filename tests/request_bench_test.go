package tests_test

import (
	"context"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/titpetric/oida"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	"github.com/titpetric/phpscript/telemetry"
)

func BenchmarkRequestSetup(b *testing.B) {
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	req.Header.Set("Cookie", "sid=abc123")

	b.Run("from-request", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = runner.FromRequest(req)
		}
	})

	b.Run("pool", func(b *testing.B) {
		pool := runner.NewRequestPool(1)
		b.ReportAllocs()
		for b.Loop() {
			ctx := pool.Acquire(req, runner.Options{})
			pool.Release(ctx)
		}
	})
}

func BenchmarkAccountRequest(b *testing.B) {
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	req.Header.Set("Cookie", "sid=abc123")
	w := httptest.NewRecorder()
	rt := testutil.Runtime(b, io.Discard, runner.Options{})

	b.ReportAllocs()
	for b.Loop() {
		rt.AccountRequest(req, w)
	}
}

func BenchmarkRegister(b *testing.B) {
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	req.Header.Set("Cookie", "sid=abc123")
	ctx := runner.FromRequest(req)
	rt := testutil.Runtime(b, io.Discard, runner.Options{})

	b.ReportAllocs()
	for b.Loop() {
		ctx.Register(rt)
	}
}

func BenchmarkMemoryAccounting(b *testing.B) {
	prog, err := parser.Parse(`<?php
$total = 0;
for ($i = 0; $i < 1000; $i++) {
	$total = $total + $i;
}
echo $total;`)
	if err != nil {
		b.Fatal(err)
	}
	run := func(b *testing.B, opts runner.Options) {
		rt := testutil.Runtime(b, io.Discard, opts)
		stdlib.Register(rt)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			rt.ResetSession(io.Discard, nil)
			if err := rt.Run(prog); err != nil {
				b.Fatal(err)
			}
		}
	}
	b.Run("off", func(b *testing.B) { run(b, runner.Options{}) })
	b.Run("limit", func(b *testing.B) { run(b, runner.Options{MemoryLimit: 1 << 30}) })
}

func BenchmarkRequestCycle(b *testing.B) {
	prog, err := parser.Parse(`<?php echo $_GET["q"], ":", $_SERVER["REQUEST_METHOD"], ":", $_REQUEST["q"];`)
	if err != nil {
		b.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	req.Header.Set("Cookie", "sid=abc123")
	ctx := runner.FromRequest(req)

	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		rt.ResetSession(io.Discard, nil)
		ctx.Register(rt)
		if err := rt.Run(prog); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRequestCycleFromRequest(b *testing.B) {
	prog, err := parser.Parse(`<?php echo $_GET["q"], ":", $_SERVER["REQUEST_METHOD"], ":", $_REQUEST["q"];`)
	if err != nil {
		b.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	req.Header.Set("Cookie", "sid=abc123")

	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ctx := runner.FromRequest(req)
		rt.ResetSession(io.Discard, nil)
		ctx.Register(rt)
		if err := rt.Run(prog); err != nil {
			b.Fatal(err)
		}
		ctx.Cleanup()
	}
}

func BenchmarkRequestCyclePool(b *testing.B) {
	prog, err := parser.Parse(`<?php echo $_GET["q"], ":", $_SERVER["REQUEST_METHOD"], ":", $_REQUEST["q"];`)
	if err != nil {
		b.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	req.Header.Set("Cookie", "sid=abc123")
	pool := runner.NewRequestPool(1)

	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ctx := pool.Acquire(req, runner.Options{})
		rt.ResetSession(io.Discard, nil)
		ctx.Register(rt)
		if err := rt.Run(prog); err != nil {
			b.Fatal(err)
		}
		pool.Release(ctx)
	}
}

func BenchmarkRequestCycleTraced(b *testing.B) {
	prog, err := parser.Parse(`<?php
class Svc {
	function step($i) {
		return $i + 1;
	}
}
$svc = new Svc;
$n = 0;
for ($i = 0; $i < 28; $i++) {
	$n = $svc->step($n);
}
echo $n, ":", $_GET["q"];`)
	if err != nil {
		b.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	reqCtx := runner.FromRequest(req)

	opts := oida.NewOptions("bench")
	opts.Enabled = true
	tracer, err := oida.New(opts)
	if err != nil {
		b.Fatal(err)
	}
	module := telemetry.NewModule(tracer)

	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)
	rt.Observe(module)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		rt.ResetSession(io.Discard, nil)
		reqCtx.Register(rt)
		err := module.TrackLifecycle(context.Background(), "bench", "bench.php", func(ctx context.Context) error {
			rt.SetContext(ctx)
			return rt.Run(prog)
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRequestCycleSvc(b *testing.B) {
	prog, err := parser.Parse(`<?php
class Svc {
	function step($i) {
		return $i + 1;
	}
}
$svc = new Svc;
$n = 0;
for ($i = 0; $i < 28; $i++) {
	$n = $svc->step($n);
}
echo $n, ":", $_GET["q"];`)
	if err != nil {
		b.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/search?q=hi&page=2", nil)
	reqCtx := runner.FromRequest(req)

	rt := testutil.Runtime(b, io.Discard, runner.Options{})
	stdlib.Register(rt)

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		rt.ResetSession(io.Discard, nil)
		reqCtx.Register(rt)
		if err := rt.Run(prog); err != nil {
			b.Fatal(err)
		}
	}
}
