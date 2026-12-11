package annotations_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/annotations"
)

type recordingService struct {
	annotations.Router
	registered []string
}

func (r *recordingService) Method(method string, path string, _ http.Handler) {
	r.registered = append(r.registered, method+" "+path)
}

func TestBindings(t *testing.T) {
	t.Parallel()
	bindings := annotations.NewBindings()
	bindings.Handle(http.MethodGet, "/first", http.NotFoundHandler())
	bindings.Handle(http.MethodPost, "/second", http.NotFoundHandler())

	service := &recordingService{}
	if err := bindings.Mount(context.Background(), service); err != nil {
		t.Fatal(err)
	}
	bindings.Handle(http.MethodGet, "/third", http.NotFoundHandler())

	want := "GET /first,POST /second,GET /third"
	if got := strings.Join(service.registered, ","); got != want {
		t.Errorf("registered %q, want %q", got, want)
	}
}

func TestBindings_Name(t *testing.T) {
	t.Parallel()
	if got := annotations.NewBindings().Name(); got != "phpbindings" {
		t.Errorf("Name() = %q, want phpbindings", got)
	}
	suffixed := annotations.NewBindings(annotations.WithModuleSuffix("shop.example.com"))
	if got := suffixed.Name(); got != "phpbindings:shop.example.com" {
		t.Errorf("Name() = %q, want the per-site name", got)
	}
}

func TestBindings_RejectsNilRouter(t *testing.T) {
	t.Parallel()
	if err := annotations.NewBindings().Mount(context.Background(), nil); err == nil {
		t.Error("a nil router was accepted, so the bound routes went nowhere")
	}
}
