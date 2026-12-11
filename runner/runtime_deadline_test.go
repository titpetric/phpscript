package runner_test

import (
	"context"
	"io"
	"testing"
	"time"

	rt "github.com/titpetric/phpscript/runner"
)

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

	hangUp()
	if err := r.ClientContext().Err(); err == nil {
		t.Error("the host ending did not reach the client context")
	}
}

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
