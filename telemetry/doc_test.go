package telemetry_test

import (
	"context"
	"errors"
	"testing"

	pkg "github.com/titpetric/phpscript/telemetry"
)

// TestInstrumentationUnderADisabledTracer covers the nil safety this package
// claims. A tracer nothing enables starts no trace and Start, StartSpan
// and Do all run on a context holding no span: every method on it does
// nothing, and Do still calls fn and returns its error unchanged.
// A binding can then instrument without testing whether telemetry is on.
func TestInstrumentationUnderADisabledTracer(t *testing.T) {
	t.Parallel()
	tracer, err := pkg.New(pkg.NewOptions("phpscript"))
	if err != nil {
		t.Fatal(err)
	}
	if tracer.Enabled() {
		t.Fatal("a tracer built from default options records, want it off until a host enables it")
	}

	ctx, trace, err := tracer.StartTrace(context.Background(), "GET /index.php")
	if !errors.Is(err, pkg.ErrDisabled) {
		t.Fatalf("StartTrace() = %v, want ErrDisabled", err)
	}
	if trace != nil {
		t.Fatalf("StartTrace() returned trace %+v, want nil", trace)
	}

	// The location a PHP frame published is still in the context and this is
	// the path a binding takes in a process where nobody turned recording on.
	ctx = pkg.WithSpanLine(pkg.WithSpanFilename(ctx, "public/index.php"), 12)

	if span := pkg.StartSpan(ctx, "SELECT users", pkg.KindDatabase); span != nil {
		t.Fatalf("StartSpan() = %+v, want nil without a trace", span)
	}
	nested, span := pkg.Start(ctx, "render", pkg.KindTemplate)
	if span != nil {
		t.Fatalf("Start() = %+v, want nil without a trace", span)
	}

	// Every method tolerates the nil receiver and a binding calls them
	// unconditionally.
	span.SetAttribute("rows", 3)
	span.RecordError(errors.New("ignored"))
	span.End()

	failure := errors.New("connect: refused")
	ran := false
	got := pkg.Do(nested, "connect", func(context.Context) error {
		ran = true
		return failure
	}, pkg.KindExternal)
	if !ran {
		t.Error("Do did not call fn, want the work run whether or not it is traced")
	}
	if !errors.Is(got, failure) {
		t.Errorf("Do() = %v, want the error fn returned", got)
	}
	if got := pkg.TraceID(nested); got != "" {
		t.Errorf("TraceID() = %q, want an empty string with nothing traced", got)
	}
}
