//go:build integration

package gitvcs_test

import (
	"bytes"
	"testing"

	pkg "github.com/titpetric/phpscript/toolchain/internal/gitvcs"
)

func TestArchive(t *testing.T) {
	seedRepo(t, "main")
	_, commit, err := pkg.Resolve(localRef)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	if err := pkg.Archive(localRef, commit, "code", &body); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body.Bytes(), []byte("file.txt")) {
		t.Fatal("archive holds no file from the sub-path")
	}
}
