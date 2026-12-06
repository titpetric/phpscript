package archive_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/archive"
)

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/app.tgz" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Last-Modified", "Mon, 01 Jan 2024 00:00:00 GMT")
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte("body"))
	}))
	defer srv.Close()

	var response *pkg.Response
	response, err := pkg.Fetch(context.Background(), srv.URL+"/app.tgz", "", "")
	if err != nil || string(response.Body) != "body" || response.ETag != `"v1"` {
		t.Fatalf("response = %+v, %v", response, err)
	}
	response, err = pkg.Fetch(context.Background(), srv.URL+"/app.tgz", `"v1"`, "")
	if err != nil || !response.NotModified {
		t.Fatalf("conditional fetch = %+v, %v", response, err)
	}
	if _, err := pkg.Fetch(context.Background(), srv.URL+"/missing", "", ""); err == nil {
		t.Fatal("a 404 answered no error")
	}
}

func TestStatusError_Error(t *testing.T) {
	err := (&pkg.StatusError{URL: "https://cdn.si/app.tgz", Status: "404 Not Found"}).Error()
	if err == "" || err == "404 Not Found" {
		t.Fatalf("error = %q", err)
	}
}
