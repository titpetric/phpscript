package gitvcs

import (
	"bytes"
	"testing"
)

func TestArchive(t *testing.T) {
	requireRepo(t)
	_, commit, err := Resolve(probeRepo)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	if err := Archive(probeRepo, commit, "code", &body); err != nil {
		t.Fatal(err)
	}
	if body.Len() == 0 {
		t.Fatal("archive answered nothing")
	}
}
