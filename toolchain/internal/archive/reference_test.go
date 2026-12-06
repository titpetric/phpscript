package archive_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/archive"
)

func TestReference(t *testing.T) {
	cases := map[string]string{
		"https://cdn.si/titpetric/mdedit.tgz?sig=abc": "cdn.si/titpetric/mdedit",
		"https://cdn.si/acme/app.tar.gz":              "cdn.si/acme/app",
		"https://cdn.si/acme/app-1.0.0.tgz#frag":      "cdn.si/acme/app-1.0.0",
		"https://cdn.si/acme/app/":                    "cdn.si/acme/app",
		"https://cdn.si/acme/app.tgz/":                "cdn.si/acme/app",
	}
	for raw, want := range cases {
		got, err := pkg.Reference(raw)
		if err != nil || got != want {
			t.Errorf("Reference(%q) = %q, %v, want %q", raw, got, err, want)
		}
	}
	if _, err := pkg.Reference("not a url"); err == nil {
		t.Fatal("a URL without a host was accepted")
	}
}
