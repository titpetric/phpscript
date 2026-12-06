package runner_test

import (
	"context"
	"io"
	"testing"
	"time"

	rt "github.com/titpetric/phpscript/runner"
)

// TestRequestScopesOnlyItsConnection separates the state a request owns from
// the state it shares. The connection and the abort policy go back when the
// handler leaves. The time limit belongs to the runtime; a handler can move
// it. php's rule holds, where the request is the script.
func TestRequestScopesOnlyItsConnection(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})
	r.SetContext(context.Background())
	r.SetTimeLimit(time.Hour)

	parked := r.Context()
	gone, disconnect := context.WithCancel(context.Background())
	leave := r.EnterRequest(gone)

	r.SetIgnoreUserAbort(true)
	r.SetTimeLimit(2 * time.Hour)
	disconnect()
	if !r.ConnectionAborted() {
		t.Error("the handler did not see its own client leave")
	}

	leave()

	if r.ConnectionAborted() {
		t.Error("the request's disconnect was left on the script")
	}
	if r.IgnoreUserAbort() {
		t.Error("the handler's abort policy was left on the script")
	}
	if r.TimeLimit() != 2*time.Hour {
		t.Errorf("limit = %s, want the handler's 2h to have moved the runtime's", r.TimeLimit())
	}
	if r.Context() != parked {
		t.Error("the context a blocked binding holds was replaced")
	}
	if err := parked.Err(); err != nil {
		t.Errorf("the context a blocked binding holds was cancelled: %v", err)
	}
}

// TestRuntime_ClientContext covers the two contexts a binding can wait on.
// Inside a handler it waits on the request's; a call that should end when
// the caller hangs up does. Outside, there is no request; the script's own
// context serves, and the same binding still has something to wait on.
// Leaving the handler restores the previous context. One request's disconnect
// stays off the next.
func TestRuntime_ClientContext(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})
	host, hangUp := context.WithCancel(context.Background())
	r.SetContext(host)

	if got := r.ClientContext(); got != host {
		t.Error("outside a handler the client context is not the one the host gave")
	}

	gone, disconnect := context.WithCancel(context.Background())
	leave := r.EnterRequest(gone)
	if got := r.ClientContext(); got != gone {
		t.Error("inside a handler the client context is not the request's")
	}

	disconnect()
	if err := r.ClientContext().Err(); err == nil {
		t.Error("the client context did not end with the connection")
	}
	// The disconnect leaves the script's own context alone and a serving
	// script answers the next request after one caller hangs up.
	if err := r.Context().Err(); err != nil {
		t.Errorf("the disconnect ended the script's context: %v", err)
	}

	leave()
	if got := r.ClientContext(); got != host {
		t.Error("the request's context was left behind as the client context")
	}
	if err := r.ClientContext().Err(); err != nil {
		t.Errorf("the request's disconnect was left on the client context: %v", err)
	}

	// The host ending is the connection ending for a script outside a handler,
	// with no other server behind it.
	hangUp()
	if err := r.ClientContext().Err(); err == nil {
		t.Error("the host ending did not reach the client context")
	}
}

// TestScriptLimitCancelsTheBindingContext is the other side: the script's own
// limit does end a parked context, as a serving script requires.
func TestScriptLimitCancelsTheBindingContext(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})
	r.SetContext(context.Background())

	parked := r.Context()
	r.SetTimeLimit(50 * time.Millisecond)

	program, err := r.Load(`<?php while (true) {}`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err == nil {
		t.Error("the limit fired but the run reported no failure")
	}

	select {
	case <-parked.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("the limit did not end the context a binding was parked on")
	}
}

// TestReleaseDeadlineStopsTheTimers keeps a limit from outliving the program
// that set it; otherwise an armed timer on a reused runtime applies a
// program's deadline to the next program.
func TestReleaseDeadlineStopsTheTimers(t *testing.T) {
	t.Parallel()
	r := mustNew(t, io.Discard, rt.Options{})
	r.SetContext(context.Background())
	r.SetTimeLimit(time.Hour)

	program, err := r.Load(`<?php echo "ran";`)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := r.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if r.TimeLimit() != 0 {
		t.Errorf("limit = %s, want it cleared", r.TimeLimit())
	}
}
