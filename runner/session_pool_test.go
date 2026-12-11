package runner_test

import (
	"bytes"
	"context"
	"io"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	"github.com/titpetric/phpscript/telemetry"
)

var isolationTree = fstest.MapFS{
	"inc.php":      {Data: []byte("<?php\nfunction inc_fn() { return \"inc\"; }\n")},
	"sub/dir.keep": {Data: []byte("")},
}

type stateRecorder struct {
	state telemetry.State
}

func (r *stateRecorder) UpdateStatus(_ context.Context, state telemetry.State) { r.state = state }

func (r *stateRecorder) Trace(context.Context, string, ...telemetry.Kind) *telemetry.Span {
	return nil
}

func runPooled(t *testing.T, rt *runner.Runtime, src string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	rt.PushOutput(&out)
	prog, err := rt.Load(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	err = rt.Run(prog)
	return out.String(), err
}

func TestSessionPoolIsolation(t *testing.T) {
	recorder := &stateRecorder{}
	pool := runner.NewSessionPool(1, func() (*runner.Runtime, error) {
		rt := mustRuntime(t, io.Discard, runner.Options{RootFS: isolationTree})
		rt.Observe(recorder)
		stdlib.Register(rt)
		rt.FreezeStdlib()
		return rt, nil
	})

	cases := []struct {
		name      string
		first     string
		firstErr  bool
		firstWant string
		second    string
		want      string
		between   func(t *testing.T, rt *runner.Runtime)
	}{
		{
			name:   "global",
			first:  `<?php $leak = "secret";`,
			second: `<?php echo isset($leak) ? "leak" : "clean";`,
			want:   "clean",
		},
		{
			name:   "constant via define",
			first:  `<?php define("POOL_LEAK", 1);`,
			second: `<?php echo defined("POOL_LEAK") ? "leak" : "clean";`,
			want:   "clean",
		},
		{
			name:   "user function",
			first:  `<?php function pool_leak_fn() {}`,
			second: `<?php echo function_exists("pool_leak_fn") ? "leak" : "clean";`,
			want:   "clean",
		},
		{
			name:   "class",
			first:  `<?php class PoolLeak {}`,
			second: `<?php echo class_exists("PoolLeak") ? "leak" : "clean";`,
			want:   "clean",
		},
		{
			name:   "interface",
			first:  `<?php interface PoolLeakContract {}`,
			second: `<?php echo "clean";`,
			want:   "clean",
			between: func(t *testing.T, rt *runner.Runtime) {
				if declared, _ := rt.InterfaceExists("PoolLeakContract", false); declared {
					t.Error("the previous request's interface survived the reset")
				}
			},
		},
		{
			name:   "static property",
			first:  `<?php class Holder { public static $n = 0; } Holder::$n = 9;`,
			second: `<?php class Holder { public static $n = 0; } echo Holder::$n;`,
			want:   "0",
		},
		{
			name:      "class constant cache",
			first:     `<?php class Version { const N = 1; } echo Version::N;`,
			firstWant: "1",
			second:    `<?php class Version { const N = 2; } echo Version::N;`,
			want:      "2",
		},
		{
			name:   "function static variable",
			first:  `<?php function counter() { static $n = 0; $n++; return $n; } counter(); counter();`,
			second: `<?php function counter() { static $n = 0; $n++; return $n; } echo counter();`,
			want:   "1",
		},
		{
			name:   "autoloader",
			first:  `<?php spl_autoload_register(function ($name) { echo "autoload:", $name; });`,
			second: `<?php echo class_exists("PoolMissing", true) ? "leak" : "clean";`,
			want:   "clean",
		},
		{
			name:   "shutdown callback",
			first:  `<?php register_shutdown_function(function () { echo "shutdown"; });`,
			second: `<?php echo "clean";`,
			want:   "clean",
		},
		{
			name:   "output buffer left open",
			first:  `<?php ob_start(); echo "hidden";`,
			second: `<?php echo ob_get_level(); echo ob_get_contents() === false ? "clean" : "leak";`,
			want:   "0clean",
		},
		{
			name:   "ignore_user_abort",
			first:  `<?php ignore_user_abort(true);`,
			second: `<?php echo "clean";`,
			want:   "clean",
			between: func(t *testing.T, rt *runner.Runtime) {
				if rt.IgnoreUserAbort() {
					t.Error("ignore_user_abort(true) survived the reset")
				}
			},
		},
		{
			name:   "set_time_limit",
			first:  `<?php set_time_limit(30);`,
			second: `<?php echo "clean";`,
			want:   "clean",
			between: func(t *testing.T, rt *runner.Runtime) {
				if limit := rt.TimeLimit(); limit != 0 {
					t.Errorf("time limit %v survived the reset", limit)
				}
			},
		},
		{
			name:   "superglobal entry",
			first:  `<?php $_GET["leak"] = "x"; $_SERVER["LEAK"] = "y";`,
			second: `<?php echo isset($_GET["leak"]) || isset($_SERVER["LEAK"]) ? "leak" : "clean";`,
			want:   "clean",
		},
		{
			name:     "uncaught error status",
			first:    `<?php pool_undefined_function();`,
			firstErr: true,
			second:   `<?php echo "clean";`,
			want:     "clean",
			between: func(t *testing.T, rt *runner.Runtime) {
				rt.SetContext(context.Background())
				if recorder.state == telemetry.StateError {
					t.Error("the previous request's error state survived the reset")
				}
			},
		},
		{
			name:      "included file",
			first:     `<?php include_once "inc.php"; echo inc_fn();`,
			firstWant: "inc",
			second:    `<?php include_once "inc.php"; echo function_exists("inc_fn") ? inc_fn() : "missing";`,
			want:      "inc",
		},
		{
			name:   "putenv",
			first:  `<?php putenv("POOL_LEAK_ENV=x");`,
			second: `<?php echo getenv("POOL_LEAK_ENV") === false ? "clean" : "leak";`,
			want:   "clean",
		},
		{
			name:   "chdir",
			first:  `<?php chdir("sub");`,
			second: `<?php echo getcwd();`,
			want:   "/",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			first, err := pool.Get()
			if err != nil {
				t.Fatal(err)
			}
			out, err := runPooled(t, first, tc.first)
			if tc.firstErr != (err != nil) {
				t.Fatalf("first program error = %v, expected an error: %v", err, tc.firstErr)
			}
			if tc.firstWant != "" && out != tc.firstWant {
				t.Fatalf("first program output = %q, want %q", out, tc.firstWant)
			}
			pool.Put(first)

			second, err := pool.Get()
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Put(second)
			if second != first {
				t.Fatal("the pool built a second runtime, so the reuse under test never happened")
			}
			if tc.between != nil {
				tc.between(t, second)
			}
			got, err := runPooled(t, second, tc.second)
			if err != nil {
				t.Fatalf("second program: %v", err)
			}
			if got != tc.want {
				t.Fatalf("second program output = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSessionPoolBounds(t *testing.T) {
	var built int
	pool := runner.NewSessionPool(1, func() (*runner.Runtime, error) {
		built++
		return mustRuntime(t, io.Discard, runner.Options{}), nil
	})

	first, err := pool.Get()
	if err != nil {
		t.Fatal(err)
	}
	second, err := pool.Get()
	if err != nil {
		t.Fatal(err)
	}
	if built != 2 {
		t.Fatalf("two Gets on an empty pool built %d runtimes, want 2", built)
	}
	pool.Put(first)
	pool.Put(second)
	got, err := pool.Get()
	if err != nil {
		t.Fatal(err)
	}
	if got != first {
		t.Fatal("Get did not return the runtime Put kept")
	}
	again, err := pool.Get()
	if err != nil {
		t.Fatal(err)
	}
	if again == second {
		t.Fatal("a Put over the pool's size kept the runtime it should drop")
	}
	if built != 3 {
		t.Fatalf("built %d runtimes, want 3: the second Put was over the bound", built)
	}
}
