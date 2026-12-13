package runner

import (
	"net/http"
	goruntime "runtime"
	"sync"
)

// RequestPool keeps request Contexts and their maps for the runtimes one host
// reuses. The pool resets a held Context for a new request; Release returns it.
type RequestPool struct {
	mu   sync.Mutex
	free []Context
	size int
}

// NewRequestPool returns a pool holding up to size Contexts. Zero size is GOMAXPROCS.
func NewRequestPool(size int) *RequestPool {
	if size <= 0 {
		size = goruntime.GOMAXPROCS(0)
	}
	return &RequestPool{free: make([]Context, 0, size), size: size}
}

// Take returns a Context reset for r, reusing a held one when there is one.
func (p *RequestPool) Take(r *http.Request, opts Options) Context {
	p.mu.Lock()
	if n := len(p.free) - 1; n >= 0 {
		c := p.free[n]
		p.free[n] = Context{}
		p.free = p.free[:n]
		p.mu.Unlock()
		c.start(r, opts)
		return c
	}
	p.mu.Unlock()
	c := newContext()
	c.start(r, opts)
	return c
}

// Release cleans up uploads and returns c to the pool.
func (p *RequestPool) Release(c Context) {
	c.release()
	p.mu.Lock()
	if len(p.free) < p.size {
		p.free = append(p.free, c)
	}
	p.mu.Unlock()
}
