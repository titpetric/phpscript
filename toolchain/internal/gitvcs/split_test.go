package gitvcs

import (
	"testing"
)

func TestSplit(t *testing.T) {
	repo, subpath, err := Split("github.com/acme/app")
	if err != nil || repo != "github.com/acme/app" || subpath != "." {
		t.Fatalf("split = %q, %q, %v", repo, subpath, err)
	}
	repo, subpath, err = Split("github.com/acme/app/code/lib")
	if err != nil || repo != "github.com/acme/app" || subpath != "code/lib" {
		t.Fatalf("split = %q, %q, %v", repo, subpath, err)
	}
	if _, _, err := Split("acme/app"); err == nil {
		t.Fatal("a reference without a host was accepted")
	}
}
