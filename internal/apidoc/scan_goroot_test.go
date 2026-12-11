package apidoc_test

import (
	"net/http"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
)

func newGorootRequest() *http.Request { return nil }

func TestScanDocsReadsGorootMembers(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Request", newGorootRequest)

	docs, err := pkg.ScanDocs(rt, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	entry := docs.Types["net/http.Request"]
	if entry == nil {
		t.Fatalf("the index documents no member of net/http.Request: %+v", docs.Types)
	}
	if got := strings.Join(entry.Fields["Method"], " "); !strings.Contains(got, "HTTP method") {
		t.Errorf("Method documents %q, want its Go doc comment", got)
	}
	cookie := entry.Methods["Cookie"]
	if cookie == nil {
		t.Fatalf("the index documents no Cookie method: %+v", entry.Methods)
	}
	if got, want := strings.Join(cookie.Params, ","), "name"; got != want {
		t.Errorf("Cookie parameters = %q, want %q", got, want)
	}
}
