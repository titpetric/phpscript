package annotations_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/annotations"
)

// TestModule covers the zero module every annotation module embeds: it
// answers the lifecycle the module leaves alone, and reports the name
// Options.Modules filters on.
func TestModule(t *testing.T) {
	t.Parallel()
	module := annotations.NewBindings(annotations.WithModuleSuffix("phpprobe"))
	if got := module.Name(); got != "phpbindings:phpprobe" {
		t.Errorf("Name() = %q, want phpbindings:phpprobe", got)
	}
	// The hooks a module leaves alone answer nil and a module writes the one
	// or two it has and inherits the rest.
	if err := module.Start(context.Background()); err != nil {
		t.Errorf("Start() = %v, want nil from the zero module", err)
	}
	if err := module.Stop(context.Background()); err != nil {
		t.Errorf("Stop() = %v, want nil from the zero module", err)
	}
}

// TestRouter covers this package's needs of a Router: a handler reaches it by
// method with a rewritten path. The registrar is the adapter. It writes to a
// recording router here.
func TestRouter(t *testing.T) {
	t.Parallel()
	recorder := &recordingRouter{}
	bindings := annotations.NewBindings()
	bindings.Handle(http.MethodGet, "/c/{tail...}", http.NotFoundHandler())
	if err := bindings.Mount(context.Background(), recorder); err != nil {
		t.Fatalf("Mount: %v", err)
	}

	if recorder.method != http.MethodGet {
		t.Errorf("method = %q, want GET", recorder.method)
	}
	// The chi spelling of a catch-all, as RenderRoutePath writes it.
	if recorder.path != "/c/*" {
		t.Errorf("path = %q, want the chi spelling", recorder.path)
	}
}

// recordingRouter is a Router that records the registration a test makes. All
// other interface methods panic: any call would claim something about the
// library nothing here states.
type recordingRouter struct {
	annotations.Router
	method string
	path   string
}

// Method records the registration.
func (r *recordingRouter) Method(method, path string, handler http.Handler) {
	r.method, r.path = method, path
}
