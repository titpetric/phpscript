package telemetry_test

import (
	"context"
	"errors"
	"testing"

	pkg "github.com/titpetric/phpscript/telemetry"
)

func newRecordingTracer(t *testing.T) *pkg.Tracer {
	t.Helper()

	options := pkg.NewOptions("phpscript")
	options.Enabled = true
	tracer, err := pkg.New(options)
	if err != nil {
		t.Fatal(err)
	}
	return tracer
}

func TestTrace(t *testing.T) {
	t.Parallel()
	tracer := newRecordingTracer(t)
	ctx, trace, err := tracer.StartTrace(context.Background(), "GET /index.php")
	if err != nil {
		t.Fatal(err)
	}

	pkg.StartSpan(ctx, "SELECT users", pkg.KindDatabase).End()
	tracer.Finish(trace)

	recorded := trace.Clone()
	if recorded.Name != "GET /index.php" {
		t.Errorf("Name = %q, want the name the trace was started under", recorded.Name)
	}
	if recorded.ID == "" {
		t.Error("ID is empty, so no log line can be matched with this trace")
	}
	if len(recorded.Spans) != 2 {
		t.Fatalf("spans = %+v, want the root span and the one below it", recorded.Spans)
	}
	if recorded.Spans[0].Name != "GET /index.php" || recorded.Spans[0].Kind != pkg.KindInternal {
		t.Errorf("root span = %+v", recorded.Spans[0])
	}
	if recorded.Spans[1].Name != "SELECT users" || recorded.Spans[1].Kind != pkg.KindDatabase {
		t.Errorf("recorded span = %+v", recorded.Spans[1])
	}
	if !recorded.Spans[1].Ended() || recorded.Spans[1].Duration <= 0 {
		t.Errorf("recorded span was not measured: %+v", recorded.Spans[1])
	}
}

func TestDo(t *testing.T) {
	t.Parallel()
	tracer := newRecordingTracer(t)
	ctx, trace, err := tracer.StartTrace(context.Background(), "job")
	if err != nil {
		t.Fatal(err)
	}

	var inner context.Context
	if err := pkg.Do(ctx, "warm cache", func(ctx context.Context) error {
		inner = ctx
		return nil
	}, pkg.KindCache); err != nil {
		t.Fatalf("Do() = %v on a call that succeeded", err)
	}
	if span := pkg.SpanFromContext(inner); span == nil || span.Name != "warm cache" {
		t.Errorf("fn ran under span %+v, want the one Do opened", span)
	}

	failure := errors.New("connect: refused")
	if got := pkg.Do(ctx, "connect", func(context.Context) error {
		return failure
	}, pkg.KindExternal); !errors.Is(got, failure) {
		t.Fatalf("Do() = %v, want the error fn returned", got)
	}

	spans := trace.Clone().Spans
	if len(spans) != 3 {
		t.Fatalf("spans = %+v, want the root span and one per call", spans)
	}
	if spans[1].Name != "warm cache" || spans[1].Kind != pkg.KindCache || spans[1].Err() != nil {
		t.Errorf("span of the call that succeeded = %+v", spans[1])
	}
	if spans[2].Name != "connect" || spans[2].Kind != pkg.KindExternal {
		t.Fatalf("span of the call that failed = %+v", spans[2])
	}
	if !spans[2].Ended() || spans[2].ErrorText != failure.Error() {
		t.Errorf("span = %+v, want it ended with the error recorded on it", spans[2])
	}
}

func TestTraceFromContext(t *testing.T) {
	t.Parallel()
	if got := pkg.TraceFromContext(context.Background()); got != nil {
		t.Errorf("TraceFromContext() = %+v on a bare context, want nil", got)
	}

	tracer := newRecordingTracer(t)
	ctx, trace, err := tracer.StartTrace(context.Background(), "GET /index.php")
	if err != nil {
		t.Fatal(err)
	}
	if got := pkg.TraceFromContext(ctx); got != trace {
		t.Errorf("TraceFromContext() = %p, want the trace %p", got, trace)
	}

	carried := pkg.WithTrace(context.Background(), trace)
	if got := pkg.TraceFromContext(carried); got != trace {
		t.Errorf("TraceFromContext() = %p after WithTrace, want %p", got, trace)
	}
}

func TestSpanFromContext(t *testing.T) {
	t.Parallel()
	if got := pkg.SpanFromContext(context.Background()); got != nil {
		t.Errorf("SpanFromContext() = %+v on a bare context, want nil", got)
	}

	tracer := newRecordingTracer(t)
	ctx, _, err := tracer.StartTrace(context.Background(), "GET /index.php")
	if err != nil {
		t.Fatal(err)
	}

	root := pkg.SpanFromContext(ctx)
	if root == nil || root.Name != "GET /index.php" {
		t.Fatalf("SpanFromContext() = %+v, want the root span", root)
	}

	nested, span := pkg.Start(ctx, "render", pkg.KindTemplate)
	if got := pkg.SpanFromContext(nested); got != span {
		t.Errorf("SpanFromContext() = %p, want the span Start opened, %p", got, span)
	}
	span.End()

	leaf := pkg.StartSpan(ctx, "SELECT users", pkg.KindDatabase)
	if got := pkg.SpanFromContext(ctx); got != root {
		t.Errorf("SpanFromContext() = %p after StartSpan, want the parent %p", got, root)
	}
	leaf.End()
}

func TestTraceID(t *testing.T) {
	t.Parallel()
	if got := pkg.TraceID(context.Background()); got != "" {
		t.Errorf("TraceID() = %q on a bare context, want an empty string", got)
	}

	tracer := newRecordingTracer(t)
	ctx, trace, err := tracer.StartTrace(context.Background(), "GET /index.php")
	if err != nil {
		t.Fatal(err)
	}
	if got := pkg.TraceID(ctx); got != trace.ID {
		t.Errorf("TraceID() = %q, want the trace identifier %q", got, trace.ID)
	}
}

func TestNewStorageDisk(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	store, err := pkg.NewStorageDisk(2, root)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Cap(); got != 2 {
		t.Errorf("Cap() = %d, want the limit the storage was built with", got)
	}

	tracer := newRecordingTracer(t)
	_, trace, err := tracer.StartTrace(context.Background(), "GET /index.php")
	if err != nil {
		t.Fatal(err)
	}
	tracer.Finish(trace)

	if err := store.Save(t.Context(), trace); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Len(t.Context()); err != nil || got != 1 {
		t.Fatalf("Len() = %d, %v, want 1 retained trace", got, err)
	}

	reopened, err := pkg.NewStorageDisk(2, root)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.Restore(t.Context()); err != nil {
		t.Fatal(err)
	}
	loaded, err := reopened.Load(t.Context(), trace.ID)
	if err != nil {
		t.Fatalf("Load() = %v, want the trace the earlier process wrote", err)
	}
	if loaded.ID != trace.ID || loaded.Name != "GET /index.php" {
		t.Errorf("Load() = %+v, want the trace that was saved", loaded)
	}
}
