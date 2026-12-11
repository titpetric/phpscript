package ps

import (
	"io"
	"os"
)

// fileStream is an *os.File that holds php's end-of-file flag.
type fileStream struct {
	*os.File
	regular bool
	eof     bool
}

func openFile(name, mode string) (*fileStream, error) {
	f, err := openMode(name, mode)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	return &fileStream{File: f, regular: err == nil && info.Mode().IsRegular()}, nil
}

func (f *fileStream) Read(p []byte) (int, error) {
	n, err := f.File.Read(p)
	if n == 0 || (f.regular && n < len(p)) {
		f.eof = true
	}
	return n, err
}

func (f *fileStream) Seek(offset int64, whence int) (int64, error) {
	pos, err := f.File.Seek(offset, whence)
	if err == nil {
		f.eof = false
	}
	return pos, err
}

func (f *fileStream) AtEOF() bool { return f.eof }

func atEOF(stream any) bool {
	r, ok := stream.(interface{ AtEOF() bool })
	return ok && r.AtEOF()
}

var _ io.ReadWriteSeeker = (*fileStream)(nil)
