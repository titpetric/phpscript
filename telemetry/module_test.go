package telemetry_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	chi "github.com/go-chi/chi/v5"

	pkg "github.com/titpetric/phpscript/telemetry"
)

// newTestModule takes the host's place: it builds the recorder the platform
// would build and passes the module its tracer.
func newTestModule(t *testing.T) *pkg.Module {
	t.Helper()

	options := pkg.NewOptions("phpscript")
	options.Enabled = true
	options.ServiceName = "phpscript"
	options.RouteFunc = func(r *http.Request) string {
		if routeContext := chi.RouteContext(r.Context()); routeContext != nil {
			return routeContext.RoutePattern()
		}
		return ""
	}
	tracer, err := pkg.New(options)
	if err != nil {
		t.Fatal(err)
	}
	return pkg.NewModule(tracer)
}

func TestModuleRecordsRequestsAndServesFrontEnd(t *testing.T) {
	t.Parallel()
	module := newTestModule(t)
	tracer := module.Tracer()

	router := chi.NewRouter()
	router.Use(tracer.Middleware)
	if err := pkg.Mount(router, tracer); err != nil {
		t.Fatal(err)
	}
	router.Get("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
		// Whatever the request runs instruments through the context, the same
		// way a PHP binding below the interpreter does.
		pkg.StartSpan(r.Context(), "load user", pkg.KindDatabase).End()
		_, _ = w.Write([]byte("user"))
	})

	recorded := httptest.NewRecorder()
	router.ServeHTTP(recorded, httptest.NewRequest(http.MethodGet, "/users/1", nil))
	if recorded.Code != http.StatusOK {
		t.Fatalf("status = %d", recorded.Code)
	}
	id := recorded.Header().Get(pkg.RequestIDHeader)
	if id == "" {
		t.Fatal("Request-Id header is empty")
	}

	traces := module.Tracer().Traces()
	if len(traces) != 1 {
		t.Fatalf("traces = %+v", traces)
	}

	// A routed request groups by its pattern. /users/1 and /users/2 become a
	// single row in the statistics, never two.
	trace := traces[0]
	if trace.Name != "GET /users/{id}" || trace.HTTP.Route != "/users/{id}" {
		t.Fatalf("trace = %+v", trace)
	}
	if len(trace.Spans) != 2 || trace.Spans[1].Name != "load user" || trace.Spans[1].Kind != pkg.KindDatabase {
		t.Fatalf("spans = %+v", trace.Spans)
	}

	front := httptest.NewRecorder()
	router.ServeHTTP(front, httptest.NewRequest(http.MethodGet, pkg.DefaultPath+"/traces", nil))
	if front.Code != http.StatusOK || !strings.Contains(front.Body.String(), pkg.DefaultPath+"/trace/"+id) {
		t.Fatalf("front end status = %d, body = %q", front.Code, front.Body.String())
	}

	// The front end is not traffic and does not record itself.
	if traces := module.Tracer().Traces(); len(traces) != 1 {
		t.Fatalf("the front end was traced: %+v", traces)
	}
}

func TestModuleObservesRuntimeReports(t *testing.T) {
	t.Parallel()
	module := newTestModule(t)

	ctx, trace, err := module.Tracer().StartTrace(context.Background(), "GET /index.php")
	if err != nil {
		t.Fatal(err)
	}

	module.UpdateStatus(ctx, pkg.StateWriting)
	module.UpdateFilename(ctx, "public/index.php")
	module.UpdateIncludedFiles(ctx, 3)
	module.Trace(ctx, "include header.php", pkg.KindTemplate).End()
	module.Tracer().Finish(trace)

	if trace.State != pkg.StateWriting {
		t.Fatalf("state = %q, want W", trace.State)
	}

	root := trace.Root()
	if root.Attributes["filename"] != "public/index.php" || root.Attributes["included_files"] != 3 {
		t.Fatalf("root span attributes = %+v", root.Attributes)
	}
	if root.SourceText() != "public/index.php" {
		t.Fatalf("root span source = %q", root.SourceText())
	}
	if len(trace.Spans) != 2 || trace.Spans[1].Kind != pkg.KindTemplate || !trace.Spans[1].Ended() {
		t.Fatalf("spans = %+v", trace.Spans)
	}
}

func TestModuleTracksLifecycleWork(t *testing.T) {
	t.Parallel()
	module := newTestModule(t)
	failure := errors.New("startup failed")

	err := module.TrackLifecycle(context.Background(), "@startup boot.php", "boot.php", func(ctx context.Context) error {
		pkg.StartSpan(ctx, "connect").End()
		return failure
	})
	if !errors.Is(err, failure) {
		t.Fatalf("error = %v, want the failure returned unchanged", err)
	}

	traces := module.Tracer().Traces()
	if len(traces) != 1 {
		t.Fatalf("traces = %+v", traces)
	}

	// Startup work arrives outside the network and lands on a background
	// trace. A request lacking a method lands there too.
	trace := traces[0]
	if trace.Name != "@startup boot.php" || trace.HTTP != nil || pkg.TraceHost(trace) != pkg.BackgroundHost {
		t.Fatalf("trace = %+v", trace)
	}
	if trace.State != pkg.StateError || trace.ErrorText != failure.Error() {
		t.Fatalf("state = %q, error = %q", trace.State, trace.ErrorText)
	}
	if len(trace.Spans) != 2 || trace.Spans[0].Filename != "boot.php" || trace.Spans[1].Filename != "boot.php" {
		t.Fatalf("spans = %+v", trace.Spans)
	}
}

func TestInstrumentationWithoutATraceDoesNothing(t *testing.T) {
	t.Parallel()
	ctx := pkg.WithSpanLine(pkg.WithSpanFilename(context.Background(), "index.php"), 12)

	span := pkg.StartSpan(ctx, "orphan", pkg.KindInternal)
	if span != nil {
		t.Fatalf("span = %+v, want nil without a trace", span)
	}

	// Every method tolerates the value; a binding can instrument
	// unconditionally.
	span.SetAttribute("key", "value")
	span.RecordError(errors.New("ignored"))
	span.End()
}
