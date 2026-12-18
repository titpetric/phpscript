package runner_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func runLimited(t testing.TB, ctx context.Context, src string, setup ...func(*runner.Runtime)) (string, error) {
	t.Helper()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(ctx)
	for _, fn := range setup {
		fn(rt)
	}

	program, err := rt.Load(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	runErr := rt.Run(program)
	return out.String(), runErr
}

func TestTimeLimitEndsALoop(t *testing.T) {
	t.Parallel()
	started := time.Now()
	_, err := runLimited(t, context.Background(), `<?php
while (true) { $n = 1; }
`, func(rt *runner.Runtime) { rt.SetTimeLimit(20 * time.Millisecond) })

	var limit *runner.TimeLimitError
	if !errors.As(err, &limit) {
		t.Fatalf("error = %v, want *runner.TimeLimitError", err)
	}
	if limit.Aborted {
		t.Error("reported as an abort, want a limit")
	}
	if got := err.Error(); got != "Maximum execution time of 20ms exceeded" {
		t.Errorf("message = %q", got)
	}
	if got := (&runner.TimeLimitError{Limit: time.Second}).Error(); got != "Maximum execution time of 1 second exceeded" {
		t.Errorf("one-second message = %q", got)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Errorf("ran for %s, want about 20ms", elapsed)
	}
}

func TestTimeLimitSleepsAreCut(t *testing.T) {
	t.Parallel()
	started := time.Now()
	synctest.Test(t, func(t *testing.T) {
		_, err := runLimited(t, context.Background(), `<?php
set_time_limit(1);
sleep(30);
echo "woke";
`)
		var limit *runner.TimeLimitError
		if !errors.As(err, &limit) {
			t.Fatalf("error = %v, want *runner.TimeLimitError", err)
		}
	})
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("slept %s, want the fake clock to cut it", elapsed)
	}
}

func TestTimeLimitZeroRemovesIt(t *testing.T) {
	t.Parallel()
	out, err := runLimited(t, context.Background(), `<?php
set_time_limit(1);
set_time_limit(0);
for ($i = 0; $i < 10000; $i++) { $n = $i; }
echo "finished";
`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != "finished" {
		t.Errorf("output = %q, want %q", out, "finished")
	}
}

func TestClientAbortEndsTheScript(t *testing.T) {
	t.Parallel()
	ctx, abort := context.WithCancel(context.Background())
	_, err := runLimited(t, ctx, `<?php
disconnect();
while (true) { $n = 1; }
`, func(rt *runner.Runtime) { rt.RegisterFunc("disconnect", abort) })

	var limit *runner.TimeLimitError
	if !errors.As(err, &limit) {
		t.Fatalf("error = %v, want *runner.TimeLimitError", err)
	}
	if !limit.Aborted {
		t.Error("reported as a limit, want an abort")
	}
}

func TestIgnoreUserAbortRunsOn(t *testing.T) {
	t.Parallel()
	ctx, abort := context.WithCancel(context.Background())
	out, err := runLimited(t, ctx, `<?php
ignore_user_abort(true);
disconnect();
$ticks = 0;
while ($ticks < 100) {
	$ticks++;
	if (connection_aborted()) {
		break;
	}
}
echo connection_aborted() ? "noticed" : "never noticed";
echo ", ran to the end";
`, func(rt *runner.Runtime) { rt.RegisterFunc("disconnect", abort) })
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.HasPrefix(out, "noticed") {
		t.Errorf("output = %q, want it to have noticed the abort", out)
	}
	if !strings.HasSuffix(out, "ran to the end") {
		t.Errorf("output = %q, want the script to have finished", out)
	}
}

func TestConnectionAbortedWithoutARequest(t *testing.T) {
	t.Parallel()
	out, err := runLimited(t, context.Background(), `<?php
var_dump(connection_aborted());
var_dump(set_time_limit(30));
ignore_user_abort(true);
var_dump(connection_aborted());
`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	want := "bool(false)\nbool(true)\nbool(false)\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestTimeLimitIsNotCatchable(t *testing.T) {
	t.Parallel()
	out, err := runLimited(t, context.Background(), `<?php
try {
	while (true) { $n = 1; }
} catch (Throwable $e) {
	echo "caught";
} finally {
	echo "finally";
}
`, func(rt *runner.Runtime) { rt.SetTimeLimit(20 * time.Millisecond) })
	if err == nil {
		t.Fatal("the limit was handled, want it reported")
	}
	if out != "" {
		t.Errorf("output = %q, want neither clause to have run", out)
	}
}

func TestShutdownRunsAfterTheLimit(t *testing.T) {
	t.Parallel()
	out, err := runLimited(t, context.Background(), `<?php
register_shutdown_function(function () {
	echo "closed";
});
while (true) { $n = 1; }
`, func(rt *runner.Runtime) { rt.SetTimeLimit(20 * time.Millisecond) })
	var limit *runner.TimeLimitError
	if !errors.As(err, &limit) {
		t.Fatalf("error = %v, want *runner.TimeLimitError", err)
	}
	if out != "closed" {
		t.Errorf("output = %q, want the shutdown callback to have run", out)
	}
}

func TestEnterRequestScopesTheConnection(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	if rt.ConnectionAborted() {
		t.Fatal("aborted before anything happened")
	}

	request, disconnect := context.WithCancel(context.Background())
	leave := rt.EnterRequest(request)
	if rt.ConnectionAborted() {
		t.Error("aborted while the request was live")
	}
	disconnect()
	if !rt.ConnectionAborted() {
		t.Error("not aborted after the request's client went away")
	}

	leave()
	if rt.ConnectionAborted() {
		t.Error("the script's own connection was reported as aborted")
	}
}

func TestTimeLimitEndsAnEmptyLoop(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"{}", "{ }", ";"} {
		t.Run(body, func(t *testing.T) {
			t.Parallel()
			done := make(chan error, 1)
			go func() {
				_, err := runLimited(t, context.Background(), "<?php\nwhile (true) "+body+"\n",
					func(rt *runner.Runtime) { rt.SetTimeLimit(20 * time.Millisecond) })
				done <- err
			}()
			select {
			case err := <-done:
				var limit *runner.TimeLimitError
				if !errors.As(err, &limit) {
					t.Fatalf("error = %v, want *runner.TimeLimitError", err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("the loop outran its 1s limit")
			}
		})
	}
}

func TestTimeLimitHoldsPastAnAbortBeingIgnored(t *testing.T) {
	t.Parallel()
	ctx, abort := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := runLimited(t, ctx, `<?php
ignore_user_abort(true);
disconnect();
while (true) { $n = 1; }
`, func(rt *runner.Runtime) {
			rt.RegisterFunc("disconnect", abort)
			rt.SetTimeLimit(20 * time.Millisecond)
		})
		done <- err
	}()

	select {
	case err := <-done:
		var limit *runner.TimeLimitError
		if !errors.As(err, &limit) {
			t.Fatalf("error = %v, want *runner.TimeLimitError", err)
		}
		if limit.Aborted {
			t.Error("reported as an abort; the script asked to ignore that")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the script outran its 1s limit after ignoring the abort")
	}
}

func TestTimeLimitDoesNotOutliveItsProgram(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var out strings.Builder
		rt := testutil.Runtime(t, &out, runner.Options{})
		stdlib.Register(rt)

		first, err := rt.Load(`<?php set_time_limit(1); echo "one";`)
		if err != nil {
			t.Fatal(err)
		}
		if err := rt.Run(first); err != nil {
			t.Fatalf("first run: %v", err)
		}
		if rt.TimeLimit() != 0 {
			t.Errorf("limit after the run = %s, want it cleared", rt.TimeLimit())
		}

		time.Sleep(1200 * time.Millisecond)

		out.Reset()
		second, err := rt.Load(`<?php echo "two";`)
		if err != nil {
			t.Fatal(err)
		}
		if err := rt.Run(second); err != nil {
			t.Fatalf("second run: %v", err)
		}
		if out.String() != "two" {
			t.Errorf("output = %q, want %q", out.String(), "two")
		}
	})
}

func TestDeadlineStillHoldsAfterAShutdownPass(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)

	first, err := rt.Load(`<?php register_shutdown_function(function () { echo "closed"; });`)
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Run(first); err != nil {
		t.Fatal(err)
	}
	if out.String() != "closed" {
		t.Fatalf("output = %q, want the callback to have run", out.String())
	}

	rt.SetTimeLimit(20 * time.Millisecond)
	done := make(chan error, 1)
	go func() {
		second, loadErr := rt.Load(`<?php while (true) { $n = 1; }`)
		if loadErr != nil {
			done <- loadErr
			return
		}
		done <- rt.Run(second)
	}()

	select {
	case err := <-done:
		var limit *runner.TimeLimitError
		if !errors.As(err, &limit) {
			t.Fatalf("error = %v, want *runner.TimeLimitError", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the second program was not bounded at all")
	}
}

func TestSetTimeLimitKeepsTheContextABindingHolds(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	rt.SetContext(context.Background())

	parked := rt.Context()
	rt.SetTimeLimit(time.Hour)
	rt.SetTimeLimit(2 * time.Hour)
	rt.SetIgnoreUserAbort(true)

	if rt.Context() != parked {
		t.Error("the context was replaced")
	}
	if err := parked.Err(); err != nil {
		t.Errorf("the parked context was cancelled: %v", err)
	}
}

func TestTimeLimitOverflow(t *testing.T) {
	t.Parallel()
	out, err := runLimited(t, context.Background(), `<?php
set_time_limit(18446744074);
for ($i = 0; $i < 10000; $i++) { $n = $i; }
echo "finished";
`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != "finished" {
		t.Errorf("output = %q, want %q", out, "finished")
	}
}

func TestIgnoreUserAbortReadsWithoutClearing(t *testing.T) {
	t.Parallel()
	ctx, abort := context.WithCancel(context.Background())
	out, err := runLimited(t, ctx, `<?php
ignore_user_abort(true);
ignore_user_abort();
disconnect();
echo "ran to the end";
`, func(rt *runner.Runtime) { rt.RegisterFunc("disconnect", abort) })
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != "ran to the end" {
		t.Errorf("output = %q, want the script to have finished past the abort", out)
	}
}
