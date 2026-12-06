package gitvcs_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/gitvcs"
)

func TestSplit(t *testing.T) {
	repo, subpath, err := pkg.Split("github.com/acme/app")
	if err != nil || repo != "github.com/acme/app" || subpath != "." {
		t.Fatalf("split = %q, %q, %v", repo, subpath, err)
	}
	repo, subpath, err = pkg.Split("github.com/acme/app/code/lib")
	if err != nil || repo != "github.com/acme/app" || subpath != "code/lib" {
		t.Fatalf("split = %q, %q, %v", repo, subpath, err)
	}
	if _, _, err := pkg.Split("acme/app"); err == nil {
		t.Fatal("a reference without a host was accepted")
	}
}
