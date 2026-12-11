package annotations_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/titpetric/phpscript/annotations"
)

func TestModule(t *testing.T) {
	t.Parallel()
	module := annotations.NewBindings(annotations.WithModuleSuffix("phpprobe"))
	if got := module.Name(); got != "phpbindings:phpprobe" {
		t.Errorf("Name() = %q, want phpbindings:phpprobe", got)
	}
	if err := module.Start(context.Background()); err != nil {
		t.Errorf("Start() = %v, want nil from the zero module", err)
	}
	if err := module.Stop(context.Background()); err != nil {
		t.Errorf("Stop() = %v, want nil from the zero module", err)
	}
}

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
	if recorder.path != "/c/*" {
		t.Errorf("path = %q, want the chi spelling", recorder.path)
	}
}

type recordingRouter struct {
	annotations.Router
	method string
	path   string
}

func (r *recordingRouter) Method(method, path string, handler http.Handler) {
	r.method, r.path = method, path
}
