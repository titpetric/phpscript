package server_test

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	pkg "github.com/titpetric/phpscript/cmd/phpscript/server"
	"github.com/titpetric/phpscript/runner"
)

// TestIndexPageFallsBackThroughTheNameList pins the lookup that answers a
// directory: index.php, then index.html. A site of static files has no
// index.php to name, and before the fallback existed its front page answered
// 404 with the file sitting there unread.
func TestIndexPageFallsBackThroughTheNameList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		files fstest.MapFS
		path  string
		body  string
	}{
		{
			name: "php index",
			files: fstest.MapFS{
				"public/index.php": {Data: []byte(`<?php echo "home";`)},
			},
			path: "/",
			body: "home",
		},
		{
			name: "static index",
			files: fstest.MapFS{
				"public/index.html": {Data: []byte(`<h1>home</h1>`)},
			},
			path: "/",
			body: "<h1>home</h1>",
		},
		{
			name: "php index wins over static",
			files: fstest.MapFS{
				"public/index.php":  {Data: []byte(`<?php echo "home";`)},
				"public/index.html": {Data: []byte(`<h1>placeholder</h1>`)},
			},
			path: "/",
			body: "home",
		},
		{
			name: "php index of a directory",
			files: fstest.MapFS{
				"public/docs/index.php": {Data: []byte(`<?php echo "docs at " . $_SERVER["SCRIPT_NAME"];`)},
			},
			path: "/docs/",
			body: "docs at /docs/index.php",
		},
		{
			name: "static index of a directory",
			files: fstest.MapFS{
				"public/docs/index.html": {Data: []byte(`<h1>docs</h1>`)},
			},
			path: "/docs/",
			body: "<h1>docs</h1>",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h, err := pkg.NewHandler(test.files)
			if err != nil {
				t.Fatal(err)
			}
			rr := fetch(h, http.MethodGet, test.path, nil)
			if rr.Code != http.StatusOK || rr.Body.String() != test.body {
				t.Fatalf("status = %d, body = %q, want %q", rr.Code, rr.Body.String(), test.body)
			}
			if contentType := rr.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
				t.Fatalf("Content-Type = %q, want text/html", contentType)
			}
		})
	}
}

// TestDirectoryWithoutAnIndexIsNotFound pins that a directory's index page
// answers the request; no other page does. A site never asked to publish a
// listing of the files below. Such a site answers a missing index as
// it answers any other dead link.
func TestDirectoryWithoutAnIndexIsNotFound(t *testing.T) {
	t.Parallel()
	h, err := pkg.NewHandler(fstest.MapFS{
		"public/index.php":        {Data: []byte(`<?php echo "home";`)},
		"public/404.html":         {Data: []byte(`<h1>gone</h1>`)},
		"public/assets/style.css": {Data: []byte(`body { color: red; }`)},
	})
	if err != nil {
		t.Fatal(err)
	}

	rr := fetch(h, http.MethodGet, "/assets/", nil)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rr.Code)
	}
	if strings.Contains(rr.Body.String(), "style.css") {
		t.Fatalf("body lists the directory: %q", rr.Body.String())
	}

	rr = fetch(h, http.MethodGet, "/assets/", map[string]string{"Accept": browserAccept})
	if rr.Code != http.StatusNotFound || rr.Body.String() != "<h1>gone</h1>" {
		t.Fatalf("status = %d, body = %q, want the site's 404 page", rr.Code, rr.Body.String())
	}
}

// TestDirectoryWithoutASlashRedirects pins that the redirect adds the trailing
// slash before the index page answers. The page's relative links resolve from
// the serving URL. /docs must become /docs/, otherwise each link points a directory
// too high.
func TestDirectoryWithoutASlashRedirects(t *testing.T) {
	t.Parallel()
	h, err := pkg.NewHandler(fstest.MapFS{
		"public/docs/index.html": {Data: []byte(`<h1>docs</h1>`)},
	})
	if err != nil {
		t.Fatal(err)
	}

	rr := fetch(h, http.MethodGet, "/docs?page=2", nil)
	if rr.Code != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want 301", rr.Code)
	}
	if location := rr.Header().Get("Location"); location != "docs/?page=2" {
		t.Fatalf("Location = %q, want the same path with a slash and the query", location)
	}
}

// TestIndexPageInAWritableDirectoryIsNotRun pins that an index page follows
// the rule for any other .php below the document root. A file a visitor put in
// a writable directory is content: it goes out as bytes and does not execute.
func TestIndexPageInAWritableDirectoryIsNotRun(t *testing.T) {
	t.Parallel()
	root := writeTree(t, fstest.MapFS{"public/uploads/index.php": {Data: []byte(`<?php echo "uploaded";`)}})
	module, err := pkg.NewModule(
		root, pkg.DefaultDocumentRoot,
		runner.Options{WritablePaths: []string{"public/uploads"}},
		false, false,
	)
	if err != nil {
		t.Fatal(err)
	}

	rr := fetch(mount(t, module), http.MethodGet, "/uploads/", nil)
	if rr.Code != http.StatusOK || rr.Body.String() != `<?php echo "uploaded";` {
		t.Fatalf("status = %d, body = %q, want the file as bytes", rr.Code, rr.Body.String())
	}
}
