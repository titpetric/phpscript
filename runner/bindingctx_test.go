package runner_test

import (
	"context"
	"io"
	"testing"
	"time"

	rt "github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/telemetry"
)

type middlewareKey struct{}

// captureBindingContext registers probe as a Go binding taking the call
// context and runs src, answering the context the binding received.
func captureBindingContext(t *testing.T, r *rt.Runtime, src string) context.Context {
	t.Helper()
	var captured context.Context
	r.RegisterFunc("probe", func(ctx context.Context) { captured = ctx })
	program, err := r.Load(src)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if captured == nil {
		t.Fatal("the binding received no context")
	}
	return captured
}

// TestBindingContextDerivesFromTheRequest covers the chain a binding's context
// resolves through while a request is live. The frame comes from the call, the
// middleware value and the cancellation from the request, and the active span
// from the session chain. A span started from the binding context lands on the
// session's trace and nests below the active region.
func TestBindingContextDerivesFromTheRequest(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	traceOptions := telemetry.NewOptions("phpscript")
	traceOptions.Enabled = true
	tracer, err := telemetry.New(traceOptions)
	if err != nil {
		t.Fatal(err)
	}
	sessionCtx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatal(err)
	}
	r.SetContext(sessionCtx)
	r.Observe(telemetry.NewModule(tracer))

	requestCtx, disconnect := context.WithCancel(
		context.WithValue(context.Background(), middlewareKey{}, "from middleware"))
	defer disconnect()
	leave := r.EnterRequest(requestCtx)

	ctx := captureBindingContext(t, r, `<?php function handler() { probe(); } handler();`)
	defer leave()

	if _, ok := rt.ScopeFromContext(ctx); !ok {
		t.Error("ScopeFromContext() = false, want the calling frame")
	}
	if got := ctx.Value(middlewareKey{}); got != "from middleware" {
		t.Errorf("middleware value = %v, want it read through the request chain", got)
	}
	region := telemetry.SpanFromContext(ctx)
	if region == nil {
		t.Fatal("the binding context carries no active region span")
	}

	nested := telemetry.StartSpan(ctx, "db.query", telemetry.KindDatabase)
	if nested == nil {
		t.Fatal("a span started from the binding context recorded nothing")
	}
	nested.End()
	spans := trace.Clone().Spans
	var query *telemetry.Span
	for _, span := range spans {
		if span.Name == "db.query" {
			query = span
		}
	}
	if query == nil {
		t.Fatalf("spans = %+v, want the query", spans)
	}
	if query.ParentID != region.ID {
		t.Errorf("query span = %+v, want it nested below span %d", query, region.ID)
	}

	disconnect()
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("the disconnect does not reach the binding context")
	}
}

// TestBindingContextIgnoreUserAbortDetaches covers the handler that asked to
// finish. The binding context keeps the request's values, drops its
// cancellation. A disconnect ends no binding work.
func TestBindingContextIgnoreUserAbortDetaches(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})

	requestCtx, disconnect := context.WithCancel(
		context.WithValue(context.Background(), middlewareKey{}, "kept"))
	leave := r.EnterRequest(requestCtx)
	defer leave()
	r.SetIgnoreUserAbort(true)

	ctx := captureBindingContext(t, r, `<?php probe();`)
	disconnect()

	if ctx.Done() != nil {
		t.Error("Done() answers a channel; a detached context has none")
	}
	if err := ctx.Err(); err != nil {
		t.Errorf("Err() = %v, want nil on a detached context", err)
	}
	if _, ok := ctx.Deadline(); ok {
		t.Error("Deadline() reports one a detached context does not carry")
	}
	if got := ctx.Value(middlewareKey{}); got != "kept" {
		t.Errorf("middleware value = %v, want it kept through the detach", got)
	}
}
