package tests

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"testing/fstest"

	"github.com/titpetric/phpscript/flatstack"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// ShareSources lays a filesystem over the fixtures of one directory, holding every body. Precompiling that tree compiles every body in a single pass.
func ShareSources(fixtures []*Fixture) {
	byRoot := map[string]fstest.MapFS{}
	for _, f := range fixtures {
		root := f.cacheRoot()
		if byRoot[root] == nil {
			byRoot[root] = fstest.MapFS{}
		}
		byRoot[root][f.sourceName()] = &fstest.MapFile{Data: []byte(f.PHP)}
	}
	for _, f := range fixtures {
		f.sources = byRoot[f.cacheRoot()]
	}
}

// Cache scopes, naming the reach of a parsed include, plus a compiled
// expression. The CLI spells them as --cache=off|worker.
const (
	CacheOff    = "off"
	CacheWorker = "worker"
)

// SetCacheScope says how far this fixture's parse caches reach.
func (f *Fixture) SetCacheScope(scope string) {
	f.cacheScope = scope
}

func (f *Fixture) caches(ctx context.Context) (*runner.IncludeCache, *runner.ExprCache) {
	switch f.cacheScope {
	case CacheOff:
		return runner.NewIncludeCache(), runner.NewExprCache()
	}
	w := currentWorker(ctx)
	// includeFor takes the fixture and not its trees, because this runs per
	// execution: building them means building the fixture's whole options
	// struct. A method value handed over as a thunk then allocates a closure
	// every time, for a cache the first run fills.
	return w.includeFor(f.cacheRoot(), f), w.expr
}

func (f *Fixture) precompileFS() []fs.FS {
	trees := []fs.FS{f.runnerOptions().RootFS}
	if f.sources != nil {
		trees = append(trees, f.sources)
	}
	return trees
}

func (f *Fixture) flatCaches(ctx context.Context) (*flatstack.IncludeCache, *flatstack.ExprCache) {
	switch f.cacheScope {
	case CacheOff:
		return flatstack.NewIncludeCache(), flatstack.NewExprCache()
	}
	w := currentWorker(ctx)
	return w.flatIncludeFor(f.cacheRoot(), f), w.flatExpr
}

func (f *Fixture) cacheMode() string {
	if f.runnerOptions().GoRuntime() {
		return runner.RuntimeGo
	}
	return runner.RuntimePHPScript
}

func (f *Fixture) acquireRuntime(ctx context.Context, out io.Writer) (*runner.Runtime, bool, error) {
	include, expr := f.caches(ctx)

	build := func() (*runner.Runtime, error) {
		rt, err := runner.New(out, f.runnerOptions())
		if err != nil {
			return nil, err
		}
		rt.SetIncludeCache(include)
		rt.SetExprCache(expr)
		return rt, nil
	}

	if f.cacheScope != CacheWorker {
		if f.interp != nil {
			// The same fixture again, under --count: the program and its AST
			// are the ones already compiled and the session resets and the
			// caches stay.
			f.interp.ResetSession(out, f.stdin())
			return f.interp, false, nil
		}
		rt, err := build()
		return rt, true, err
	}

	w := currentWorker(ctx)
	key := f.runtimeKey()
	root := f.cacheRoot()
	if w.interp != nil && w.interpKey == key {
		if w.interpRoot != root {
			if err := f.rebindRuntime(w.interp, include); err != nil {
				return nil, false, err
			}
			w.interpRoot = root
		} else {
			w.interp.SetIncludeCache(include)
		}
		// The precompile filled these caches for the folder. ReleaseGroup drops them.
		w.interp.ResetSession(out, f.stdin())
		return w.interp, false, nil
	}

	rt, err := build()
	if err != nil {
		return nil, false, err
	}
	w.interp = rt
	w.interpKey = key
	w.interpRoot = root
	return rt, true, nil
}

func (f *Fixture) rebindRuntime(rt *runner.Runtime, include *runner.IncludeCache) error {
	if err := rt.RebindRoot(f.runnerOptions().RootFS, include); err != nil {
		return err
	}
	stdlib.RegisterFS(rt, f.RootDir())
	return nil
}

func (f *Fixture) runtimeKey() string {
	if f.runtimeKeyS == "" {
		// The providers are per-suite state a root change does not replace.
		f.runtimeKeyS = fmt.Sprintf("%s\x00%v\x00%p\x00%p", f.Runtime, f.Options, f.database, f.mail)
	}
	return f.runtimeKeyS
}

// worker holds the state a serial worker loop reuses across fixtures.
type worker struct {
	include     map[string]*runner.IncludeCache
	flatInclude map[string]*flatstack.IncludeCache
	expr        *runner.ExprCache
	flatExpr    *flatstack.ExprCache

	// The runtime this worker reuses, and the key it serves. A single
	// runtime per worker bounds the run's memory by --parallel. Fixture count
	// does not bound it.
	interp     *runner.Runtime
	interpKey  string
	interpRoot string
	flatRT     *flatstack.Runtime
	flatKey    string
	flatRoot   string
}

func newWorker() *worker {
	return &worker{
		include:     map[string]*runner.IncludeCache{},
		flatInclude: map[string]*flatstack.IncludeCache{},
		expr:        runner.NewExprCache(),
		flatExpr:    flatstack.NewExprCache(),
	}
}

// ReleaseGroup drops the caches and runtimes a finished folder left on its workers.
func ReleaseGroup(fixtures []*Fixture) {
	roots := make(map[string]struct{}, len(fixtures))
	for _, f := range fixtures {
		roots[f.cacheRoot()] = struct{}{}
		f.Release()
	}
	workersMu.Lock()
	defer workersMu.Unlock()
	for _, w := range workers {
		for key := range w.include {
			if _, ok := roots[cacheKeyRoot(key)]; ok {
				delete(w.include, key)
			}
		}
		for key := range w.flatInclude {
			if _, ok := roots[cacheKeyRoot(key)]; ok {
				delete(w.flatInclude, key)
			}
		}
		w.expr.Clear()
		w.flatExpr.Clear()
	}
}

func cacheKeyRoot(key string) string {
	at := strings.LastIndexByte(key, 0)
	if at < 0 {
		return key
	}
	return key[:at]
}

func (w *worker) includeFor(root string, f *Fixture) *runner.IncludeCache {
	key := root + "\x00" + f.cacheMode()
	if c, ok := w.include[key]; ok {
		return c
	}
	c := runner.NewIncludeCache()
	w.include[key] = c
	for _, tree := range f.precompileFS() {
		// A fixture run reads no heap figure and the account costs two collections.
		runner.Precompiler{Root: tree, Includes: c, GoRuntime: f.runnerOptions().GoRuntime(), SkipAccount: true}.Run()
	}
	return c
}

func (w *worker) flatIncludeFor(root string, f *Fixture) *flatstack.IncludeCache {
	key := root + "\x00" + f.cacheMode()
	if c, ok := w.flatInclude[key]; ok {
		return c
	}
	c := flatstack.NewIncludeCache()
	w.flatInclude[key] = c
	return c
}

// workers is the pool a worker-scoped run draws from, indexed by WithWorker's id, zero outside a loop.
var (
	workersMu sync.Mutex
	workers   = map[int]*worker{}
	workerKey = new(int)
)

func currentWorker(ctx context.Context) *worker {
	id := 0
	if got, ok := ctx.Value(workerKey).(int); ok {
		id = got
	}
	workersMu.Lock()
	defer workersMu.Unlock()
	if w, ok := workers[id]; ok {
		return w
	}
	w := newWorker()
	workers[id] = w
	return w
}

func (f *Fixture) cacheRoot() string {
	if f.rootKey != "" {
		return f.rootKey
	}
	f.rootKey = f.buildCacheRoot()
	return f.rootKey
}

func (f *Fixture) buildCacheRoot() string {
	root := absPath(f.cwd, f.RootDir())
	if f.appRoot != "" {
		return root + "\x00" + absPath(f.cwd, f.appRoot)
	}
	return root
}

func absPath(cwd, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	if cwd != "" {
		return filepath.Join(cwd, p)
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

func (f *Fixture) cleanState() bool { return f.cacheScope == CacheOff }

func (f *Fixture) acquireFlatRuntime(ctx context.Context, out io.Writer) (*flatstack.Runtime, *flatstack.ExprCache, bool, error) {
	include, expr := f.flatCaches(ctx)

	build := func() (*flatstack.Runtime, error) {
		rt, err := flatstack.New(out, f.runnerOptions())
		if err != nil {
			return nil, err
		}
		rt.SetIncludeCache(include)
		rt.SetExprCache(expr)
		return rt, nil
	}

	if f.cacheScope != CacheWorker {
		if f.flatRT != nil {
			// The same fixture again, under --count: the session resets and
			// the caches stay.
			f.flatRT.ResetSession(out, f.stdin())
			return f.flatRT, f.flatExpr, false, nil
		}
		rt, err := build()
		return rt, expr, true, err
	}

	w := currentWorker(ctx)
	key := f.runtimeKey()
	root := f.cacheRoot()
	if w.flatRT != nil && w.flatKey == key {
		if w.flatRoot != root {
			if err := f.rebindRuntime(w.flatRT, include); err != nil {
				return nil, nil, false, err
			}
			w.flatRoot = root
		} else {
			w.flatRT.SetIncludeCache(include)
		}
		// ResetSession between fixtures: see acquireRuntime.
		w.flatRT.ResetSession(out, f.stdin())
		return w.flatRT, expr, false, nil
	}

	rt, err := build()
	if err != nil {
		return nil, nil, false, err
	}
	w.flatRT = rt
	w.flatKey = key
	w.flatRoot = root
	return rt, expr, true, nil
}
