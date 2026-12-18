package runner

import (
	"io"
	nethttp "net/http"
	"reflect"
)

// handlerInterface is the interface net/http takes a handler by.
var handlerInterface = reflect.TypeOf((*nethttp.Handler)(nil)).Elem()

// handlerFuncType is the named func type net/http declares.
var handlerFuncType = reflect.TypeOf(nethttp.HandlerFunc(nil))

// handlerSigType is the unnamed signature HandleFunc takes.
var handlerSigType = reflect.TypeOf((func(nethttp.ResponseWriter, *nethttp.Request))(nil))

func isHandlerType(want reflect.Type) bool {
	return want == handlerInterface || want == handlerFuncType || want == handlerSigType
}

// HandlerFunc converts a PHP callable into an http.HandlerFunc run on a worker fork.
func (rt *Runtime) HandlerFunc(callable *Callable) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if callable == nil {
			nethttp.Error(w, nethttp.StatusText(nethttp.StatusInternalServerError), nethttp.StatusInternalServerError)
			return
		}
		job := &handlerJob{w: &responseTracker{ResponseWriter: w}, callable: callable, request: r}
		if !rt.httpWorkers().Submit(r.Context(), job) {
			return
		}
		if job.err != nil && !job.w.wrote {
			nethttp.Error(w, nethttp.StatusText(nethttp.StatusInternalServerError), nethttp.StatusInternalServerError)
		}
	}
}

func (rt *Runtime) httpWorkers() *Pool {
	rt.handlerPoolOnce.Do(func() {
		rt.handlerPool = NewPool(rt, 0, 0, nil)
	})
	return rt.handlerPool
}

// handlerJob runs one request's callable on a worker runtime.
type handlerJob struct {
	w        *responseTracker
	callable *Callable
	request  *nethttp.Request
	err      error
}

func (j *handlerJob) Run(rt *Runtime) {
	rt.PushOutput(j.w)
	defer rt.PopOutput()
	if _, err := j.callable.Invoke(rt, j.w, j.request); err != nil {
		rt.RecordError(err)
		j.err = err
	}
}

// responseTracker records whether the handler began its response.
type responseTracker struct {
	nethttp.ResponseWriter
	wrote bool
}

func (t *responseTracker) WriteHeader(status int) {
	t.wrote = true
	t.ResponseWriter.WriteHeader(status)
}

func (t *responseTracker) Write(p []byte) (int, error) {
	t.wrote = true
	return t.ResponseWriter.Write(p)
}

func (t *responseTracker) WriteString(s string) (int, error) {
	t.wrote = true
	if sw, ok := t.ResponseWriter.(io.StringWriter); ok {
		return sw.WriteString(s)
	}
	return t.ResponseWriter.Write([]byte(s))
}

func (t *responseTracker) Unwrap() nethttp.ResponseWriter { return t.ResponseWriter }
