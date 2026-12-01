package gitvcs

import (
	"bytes"
	"testing"
)

func TestArchive(t *testing.T) {
	seedRepo(t, "main")
	_, commit, err := Resolve(localRef)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	if err := Archive(localRef, commit, "code", &body); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(body.Bytes(), []byte("file.txt")) {
		t.Fatal("archive holds no file from the sub-path")
	}
}
