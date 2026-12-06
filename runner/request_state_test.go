package runner_test

import (
	"context"
	"io"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRequestState covers the save and restore pair the mux defers around a
// handler: BeginRequest records the connection, clears the abort choice and
// marks the request live, and EndRequest puts every saved field back, nesting
// included.
func TestRequestState(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})
	r.SetIgnoreUserAbort(true)

	outer, cancelOuter := context.WithCancel(context.Background())
	defer cancelOuter()
	saved := r.BeginRequest(outer)

	if r.IgnoreUserAbort() {
		t.Error("a new request starts with the abort observed")
	}
	if r.ClientContext() != outer {
		t.Error("ClientContext() is not the request entered")
	}

	inner, cancelInner := context.WithCancel(context.Background())
	defer cancelInner()
	var nested rt.RequestState = r.BeginRequest(inner)
	if r.ClientContext() != inner {
		t.Error("ClientContext() is not the nested request")
	}
	r.EndRequest(nested)
	if r.ClientContext() != outer {
		t.Error("EndRequest does not restore the outer request")
	}

	r.EndRequest(saved)
	if !r.IgnoreUserAbort() {
		t.Error("EndRequest does not restore the abort choice")
	}
}
