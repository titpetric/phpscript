package testcmd

import (
	"context"
	"io/fs"
)

// Module runs the fixtures of one filesystem tree.
type Module struct {
	src fs.FS
}

// New binds the test command to the tree below src.
func New(src fs.FS) *Module {
	return &Module{src: src}
}

// Run executes the fixtures below args, with paths relative to the module root.
func (m *Module) Run(ctx context.Context, args []string, opts Options) error {
	return runSource(ctx, args, opts, m.src)
}
