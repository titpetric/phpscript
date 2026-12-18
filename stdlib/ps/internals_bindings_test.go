package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
	internals "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegisterInternals(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, &strings.Builder{}, runner.Options{})
	for _, name := range []string{"memory_get_usage", "memory_get_peak_usage"} {
		if rt.FunctionExists(name) {
			t.Fatalf("a bare runtime answers for %s before anything registered it", name)
		}
	}

	internals.RegisterInternals(rt)
	for _, name := range []string{"memory_get_usage", "memory_get_peak_usage"} {
		if !rt.FunctionExists(name) {
			t.Errorf("%s does not resolve after Register", name)
		}
	}

	program, err := parser.Parse(`<?php echo memory_get_usage(true) === memory_get_usage() ? "[same]" : "[differs]";`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt = testutil.Runtime(t, &out, runner.Options{})
	internals.RegisterInternals(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.String() != "[same]" {
		t.Errorf("output = %q, want the argument to change nothing", out.String())
	}
}

func runInternalsScript(t *testing.T, src string, opts runner.Options) (string, error) {
	t.Helper()
	prog, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, opts)
	stdlib.Register(rt)
	err = rt.Run(prog)
	return out.String(), err
}

func TestMemoryGetUsage(t *testing.T) {
	t.Parallel()
	src := `<?php
$m0 = memory_get_usage();
$large = "hello world this is a test string allocated in the frame";
$m1 = memory_get_usage();
unset($large);
$m2 = memory_get_usage();
if ($m1 > $m0 && $m2 < $m1) {
    echo "ok";
} else {
    echo "fail: m0=" . $m0 . " m1=" . $m1 . " m2=" . $m2;
}
`
	out, err := runInternalsScript(t, src, runner.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "ok" {
		t.Fatalf("expected ok, got: %s", out)
	}
}

func TestMemoryLimitExhaustion(t *testing.T) {
	t.Parallel()
	src := `<?php
try {
    $a = [];
    for ($i = 0; $i < 100000; $i++) {
        $a[] = str_repeat("x", 1000);
    }
    echo "unreachable";
} catch (RuntimeException $e) {
    echo "caught_runtime: " . get_class($e);
}
`
	limit, _ := runner.ParseSize("1M")
	out, err := runInternalsScript(t, src, runner.Options{MemoryLimit: limit})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "caught_runtime: RuntimeException" {
		t.Fatalf("expected 'caught_runtime: RuntimeException', got %q", out)
	}
}

func TestExceptionCatchHierarchy(t *testing.T) {
	t.Parallel()
	src := `<?php
try {
    $s = "";
    for ($i = 0; $i < 100000; $i++) {
        $s = $s . str_repeat("y", 400000);
    }
    echo "unreachable";
} catch (Exception $e) {
    echo "caught_by_exception_base: " . get_class($e);
}
`
	limit, _ := runner.ParseSize("1M")
	out, err := runInternalsScript(t, src, runner.Options{MemoryLimit: limit})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "caught_by_exception_base: RuntimeException" {
		t.Fatalf("expected 'caught_by_exception_base: RuntimeException', got %q", out)
	}
}

func TestMemoryLimitUncaught(t *testing.T) {
	t.Parallel()
	src := `<?php
$a = [];
for ($i = 0; $i < 100000; $i++) {
    $a[] = str_repeat("x", 1000);
}
echo "unreachable";
`
	limit, _ := runner.ParseSize("1M")
	out, err := runInternalsScript(t, src, runner.Options{MemoryLimit: limit})
	if err == nil {
		t.Fatalf("expected a memory limit error, got output %q", out)
	}
	if !strings.Contains(err.Error(), "Allowed memory size") {
		t.Fatalf("expected an exhaustion message, got: %v", err)
	}
}

func TestFrameRelease(t *testing.T) {
	t.Parallel()
	src := `<?php
function eat() {
    $x = str_repeat("a", 100000);
    return 1;
}
$m0 = memory_get_usage();
for ($i = 0; $i < 100; $i++) {
    eat();
}
$m1 = memory_get_usage();
echo ($m1 - $m0 < 10000) ? "ok" : "leaked: " . ($m1 - $m0);
`
	out, err := runInternalsScript(t, src, runner.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "ok" {
		t.Fatalf("expected ok, got: %s", out)
	}
}

func TestAliasCountedOnce(t *testing.T) {
	t.Parallel()
	src := `<?php
$a = [];
for ($i = 0; $i < 100; $i++) {
    $a[] = str_repeat("z", 1000);
}
$u1 = memory_get_usage();
$b = $a;
$u2 = memory_get_usage();
echo ($u2 - $u1 < 1000) ? "ok" : "double counted: " . ($u2 - $u1);
`
	out, err := runInternalsScript(t, src, runner.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "ok" {
		t.Fatalf("expected ok, got: %s", out)
	}
}

func TestMemoryPeak(t *testing.T) {
	t.Parallel()
	src := `<?php
$big = str_repeat("c", 100000);
$u = memory_get_usage();
unset($big);
$peak = memory_get_peak_usage();
$now = memory_get_usage();
echo ($peak >= $u && $now < $u) ? "ok" : "peak=$peak u=$u now=$now";
`
	out, err := runInternalsScript(t, src, runner.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "ok" {
		t.Fatalf("expected ok, got: %s", out)
	}
}

func TestCatchMultiType(t *testing.T) {
	t.Parallel()
	src := `<?php
try {
    throw new RuntimeException("custom boom", 42);
} catch (InvalidArgumentException|RuntimeException $e) {
    echo "caught_multi: " . $e->getMessage() . " class: " . get_class($e);
}
`
	out, err := runInternalsScript(t, src, runner.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "caught_multi: custom boom class: RuntimeException" {
		t.Fatalf("expected 'caught_multi: custom boom class: RuntimeException', got %q", out)
	}
}
