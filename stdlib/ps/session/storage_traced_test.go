package session_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps/session"
	"github.com/titpetric/phpscript/telemetry"
)

// TestSessionStorageRecordsSpans covers a save, a hit and a miss, each a cache
// span the manager's storage records. The session ID never reaches an
// attribute.
func TestSessionStorageRecordsSpans(t *testing.T) {
	t.Parallel()
	traceOptions := telemetry.NewOptions("phpscript")
	// oida records only when a caller enables it. A test that reads its
	// traces back must do so.
	traceOptions.Enabled = true
	tracer, err := telemetry.New(traceOptions)
	if err != nil {
		t.Fatal(err)
	}
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatal(err)
	}

	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	rt.SetContext(ctx)
	request := runner.NewContext()
	request.Register(rt)
	ctx = rt.Context()

	manager, err := pkg.NewManager(pkg.NewStorageMemory())
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.Start(ctx, "42"); err != nil {
		t.Fatal(err)
	}
	if got, err := manager.Get(ctx); err != nil || got != "42" {
		t.Fatalf("Get() = %q, %v, want the stored user", got, err)
	}

	// A second manager holds no session; a well-formed cookie names one the
	// store does not hold, which is the miss.
	const missing = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	request.Headers["Authorize"] = missing
	other, err := pkg.NewManager(pkg.NewStorageMemory())
	if err != nil {
		t.Fatal(err)
	}
	if valid, err := other.Valid(ctx); err != nil || valid {
		t.Fatalf("Valid() = %t, %v, want a missing session", valid, err)
	}

	spans := trace.Clone().Spans[1:]
	if len(spans) != 3 {
		t.Fatalf("spans = %+v", spans)
	}
	for _, span := range spans {
		if span.Kind != telemetry.KindCache || !span.Ended() {
			t.Fatalf("session span = %+v", span)
		}
	}
	if spans[0].Name != "session save" || spans[0].Attributes["bytes"] != 2 {
		t.Fatalf("save span = %+v", spans[0])
	}
	if spans[1].Name != "session load" || spans[1].Attributes["hit"] != true || spans[1].Attributes["bytes"] != 2 {
		t.Fatalf("load span = %+v", spans[1])
	}

	// A missing session records a miss. The trace still completes. The session
	// ID must never reach the front end.
	if spans[2].Attributes["hit"] != false || spans[2].Err() != nil {
		t.Fatalf("miss span = %+v", spans[2])
	}
	for _, span := range spans {
		for key, value := range span.Attributes {
			if text, ok := value.(string); ok && len(text) == 64 {
				t.Fatalf("span %q recorded a session ID in %q", span.Name, key)
			}
		}
	}
}
