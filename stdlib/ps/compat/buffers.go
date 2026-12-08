package compat

import (
	"bytes"
	"io"

	"github.com/titpetric/phpscript/runner"
)

// buffers holds one runtime's output buffering levels, typed for ob_get_contents.
type buffers struct {
	rt    *runner.Runtime
	stack []*bytes.Buffer
	free  []*bytes.Buffer
}

func newBuffers(rt *runner.Runtime) *buffers {
	return &buffers{rt: rt}
}

// push starts a buffering level, backing ob_start.
func (b *buffers) push() {
	var buffer *bytes.Buffer
	if n := len(b.free); n > 0 {
		buffer = b.free[n-1]
		b.free = b.free[:n-1]
		buffer.Reset()
	} else {
		buffer = &bytes.Buffer{}
	}
	b.stack = append(b.stack, buffer)
	b.rt.PushOutput(buffer)
}

// level reports how many levels are active, backing ob_get_level.
func (b *buffers) level() int { return len(b.stack) }

// reset drops every buffering level a program left open.
func (b *buffers) reset() {
	for _, buffer := range b.stack {
		buffer.Reset()
		b.free = append(b.free, buffer)
	}
	b.stack = b.stack[:0]
}

// contents returns the innermost buffer without ending it. It answers false when no buffer is active.
func (b *buffers) contents() (string, bool) {
	if len(b.stack) == 0 {
		return "", false
	}
	return b.stack[len(b.stack)-1].String(), true
}

// pop ends the innermost level and returns its contents, writing them on when flush is true.
func (b *buffers) pop(flush bool) (string, bool) {
	if len(b.stack) == 0 {
		return "", false
	}
	last := len(b.stack) - 1
	buffer := b.stack[last]
	contents := buffer.String()
	b.stack = b.stack[:last]
	buffer.Reset()
	b.free = append(b.free, buffer)
	b.rt.PopOutput()
	if flush {
		// Writing after the pop targets the enclosing level and nested buffers
		// compose. WriteString, not Write: a []byte conversion here would copy
		// the whole page every time a template engine flushes one.
		if _, err := io.WriteString(b.rt.Output(), contents); err != nil {
			return contents, true
		}
	}
	return contents, true
}
