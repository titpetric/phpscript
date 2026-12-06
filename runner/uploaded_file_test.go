package runner_test

import (
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestUploadedFile covers the shape a $_FILES entry exposes. Name is the base
// name; FullPath is the path the client sent, used by a directory upload to
// report where in its tree a file sat. Both are the client's word; TmpName is
// the only path on this host.
func TestUploadedFile(t *testing.T) {
	t.Parallel()
	file := &rt.UploadedFile{
		Name:     "report.pdf",
		FullPath: "quarter/report.pdf",
		Type:     "application/pdf",
		TmpName:  "/tmp/phpscript-upload-1",
		Size:     2048,
		Error:    rt.UploadErrOK,
	}

	if file.Error != rt.UploadErrOK {
		t.Errorf("a stored part carries error %d, want UploadErrOK", file.Error)
	}
	if file.TmpName == "" {
		t.Error("a stored part names no temporary copy")
	}
	if file.Name == file.FullPath {
		t.Error("Name and FullPath are the same, so the directory part was not taken off")
	}
}
