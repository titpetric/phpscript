package runner_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// runBinding registers fn under name, runs src, and returns the script's
// printed output along with the run error.
func runBinding(t *testing.T, name string, fn any, src string) (string, error) {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	rt.RegisterFunc(name, fn)
	runErr := rt.Run(program)
	return out.String(), runErr
}

// Both dispatch paths coerce a string parameter the way PHP renders the value.
// fastInvoker covers func(string) string; func(string, string) string falls
// through to reflection, where Go's own conversion would render int64(65) as
// the code point "A".
func TestInvokeStringArgumentCoercion(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fn   any
		src  string
		want string
	}{
		{
			name: "fast path",
			fn:   func(s string) string { return "[" + s + "]" },
			src:  `<?php echo shout(65);`,
			want: "[65]",
		},
		{
			name: "reflect path",
			fn:   func(a, b string) string { return "[" + a + "|" + b + "]" },
			src:  `<?php echo shout(65, 66);`,
			want: "[65|66]",
		},
		{
			name: "reflect path, mixed types",
			fn:   func(a, b string) string { return "[" + a + "|" + b + "]" },
			src:  `<?php echo shout(1.5, true);`,
			want: "[1.5|1]",
		},
		{
			name: "strings pass through untouched",
			fn:   func(s string) string { return "[" + s + "]" },
			src:  `<?php echo shout("A");`,
			want: "[A]",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := runBinding(t, "shout", test.fn, test.src)
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if out != test.want {
				t.Fatalf("got %q, want %q", out, test.want)
			}
		})
	}
}

// Both dispatch paths refuse a call passing more arguments than the binding
// declares, as PHP refuses it for an internal function. reflect.Value
// .Call panics on the same call. The check runs before either path.
func TestInvokeTooManyArguments(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fn   any
		src  string
	}{
		{"fast path", func(v any) any { return v }, `<?php echo shout(1, 2);`},
		{"reflect path", func(a, b string) string { return a + b }, `<?php echo shout("a", "b", "c");`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := runBinding(t, "shout", test.fn, test.src)
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			if !strings.Contains(err.Error(), "expects at most") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// The refusal reports the two numbers a script can act on: the parameters it
// may fill and the arguments it wrote. A binding declaring the runtime context
// arrives with that context prepended. The Go signature counts one extra
// parameter. A count including the context names a limit the signature does
// not accept. A call at that limit fails with the same message.
func TestInvokeTooManyArgumentsCountsPHPArguments(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		fn      any
		src     string
		wantErr string
	}{
		{
			name:    "no context to discount",
			fn:      func(a, b string) string { return a + b },
			src:     `<?php echo shout("a", "b", "c");`,
			wantErr: "shout() expects at most 2 arguments, 3 given",
		},
		{
			name:    "a context the script never wrote",
			fn:      func(_ context.Context, a, b string) string { return a + b },
			src:     `<?php echo shout("a", "b", "c");`,
			wantErr: "shout() expects at most 2 arguments, 3 given",
		},
		{
			name:    "one parameter behind a context, so the singular",
			fn:      func(_ context.Context, a string) string { return a },
			src:     `<?php echo shout("a", "b");`,
			wantErr: "shout() expects at most 1 argument, 2 given",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := runBinding(t, "shout", test.fn, test.src)
			if err == nil {
				t.Fatal("want an error, got nil")
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("err = %v, want %q", err, test.wantErr)
			}
		})
	}
}

// Fewer arguments than the binding declares stays legal: a Go binding spells
// PHP's optional parameters as extra parameters; the runtime zero-pads them.
func TestInvokeTooFewArgumentsPads(t *testing.T) {
	t.Parallel()
	out, err := runBinding(t, "shout", func(a, b string) string { return "[" + a + "|" + b + "]" }, `<?php echo shout("a");`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != "[a|]" {
		t.Fatalf("got %q, want %q", out, "[a|]")
	}
}

// A Go method reached through PHP follows the same argument rules as a
// registered function: the method path refuses the surplus and panics nowhere
// inside reflect.Value.Call. The message names the method a script typed.
type counter struct{}

func (counter) Add(a, b string) string { return a + b }

// Tally declares a runtime context, and the method path counts its argument
// numbers and positions for a signature with one parameter more than a
// script calls.
func (counter) Tally(_ context.Context, a string, _ int64) string { return a }

func TestInvokeMethodArgumentRules(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		src     string
		want    string
		wantErr string
	}{
		{
			name: "coerces a string parameter as PHP renders it",
			src:  `<?php $c = new Counter; echo $c->add(65, 66);`,
			want: "6566",
		},
		{
			name: "pads an omitted trailing argument",
			src:  `<?php $c = new Counter; echo $c->add("a");`,
			want: "a",
		},
		{
			name:    "refuses a surplus argument",
			src:     `<?php $c = new Counter; echo $c->add("a", "b", "c");`,
			wantErr: "add() expects at most 2 arguments, 3 given",
		},
		{
			name:    "counts no injected context in the surplus",
			src:     `<?php $c = new Counter; echo $c->tally("a", 1, "c");`,
			wantErr: "tally() expects at most 2 arguments, 3 given",
		},
		{
			name: "names the position a script wrote, behind a context",
			src:  `<?php $c = new Counter; try { $c->tally("a", array()); } catch (Throwable $e) { echo $e->getMessage(); }`,
			want: "tally(): Argument #2 must be of type int, array given",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := parser.Parse(test.src)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			var out strings.Builder
			rt := testutil.Runtime(t, &out, runner.Options{})
			rt.RegisterConstructor("Counter", func() counter { return counter{} })
			runErr := rt.Run(program)
			if test.wantErr != "" {
				if runErr == nil || !strings.Contains(runErr.Error(), test.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", runErr, test.wantErr)
				}
				return
			}
			if runErr != nil {
				t.Fatalf("run: %v", runErr)
			}
			if out.String() != test.want {
				t.Fatalf("got %q, want %q", out.String(), test.want)
			}
		})
	}
}

// runInstant runs src with the standard library registered and $t bound to a
// known instant, and returns the script's printed output.
//
// The prelude builds the instant with the bindings a script uses, and the PHP
// spelling in these tests is the spelling the runtime actually ships. A
// test-only class would name a Go symbol that does not exist, and the point of
// these tests is that the mapping between the two languages holds.
func runInstant(t *testing.T, src string) string {
	t.Helper()
	const prelude = `<?php set_timezone("UTC"); $t = DateTime::parse("2006-01-02 15:04:05", "2026-08-26 14:48:00"); `
	program, err := parser.Parse(prelude + src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	return out.String()
}

// instant is the value runInstant's prelude constructs, as a Go value. A test
// states its expectation as time.Time's own rendering, never by copying a
// string out of a previous run.
var instant = time.Date(2026, time.August, 26, 14, 48, 0, 0, time.UTC)

// A string passed to a Go API that declares time.Duration uses Go's duration
// syntax. The rule holds at the shared reflection boundary, and automatically
// exposed methods such as time.Time.Add need no PHP-specific adapter.
func TestInvokeMethodParsesDurationString(t *testing.T) {
	t.Parallel()
	if got := runInstant(t, `echo $t->add("30m")->format("15:04");`); got != "15:18" {
		t.Fatalf("got %q, want %q", got, "15:18")
	}
}

// A Go callable with a multi-value result hands PHP a list, in declaration
// order. Keeping only the first answers a different question: time.Time.ISOWeek
// returns (year, week), and dropping the tail reduces $t->iso_week() to the
// year.
func TestInvokeSeveralResultsBecomeAList(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fn   any
		src  string
		want string
	}{
		{
			name: "two results",
			fn:   func() (int64, int64) { return 2026, 35 },
			src:  `<?php list($year, $week) = probe(); echo $year, "-", $week;`,
			want: "2026-35",
		},
		{
			name: "mixed types keep their own",
			fn:   func() (string, int64) { return "UTC", 0 },
			src:  `<?php list($name, $offset) = probe(); echo $name, ":", $offset;`,
			want: "UTC:0",
		},
		{
			name: "a trailing error is still thrown, not listed",
			fn:   func() (int64, int64, error) { return 1, 2, nil },
			src:  `<?php echo count(probe());`,
			want: "2",
		},
		{
			name: "one result is the value itself, not a one-element list",
			fn:   func() int64 { return 7 },
			src:  `<?php echo probe();`,
			want: "7",
		},
		{
			name: "a nil first result no longer promotes the second",
			fn:   func() (any, bool) { return nil, true },
			src:  `<?php $r = probe(); var_dump($r[0]); var_dump($r[1]);`,
			want: "NULL\nbool(true)\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := runBindingWithStdlib(t, "probe", test.fn, test.src)
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if out != test.want {
				t.Fatalf("got %q, want %q", out, test.want)
			}
		})
	}
}

// A Go value that spells itself echoes that spelling, even when empty.
// A named Go integer counts as an integer in arithmetic. Both reach PHP
// through automatic method dispatch, without a hand-written shim to convert
// them.
func TestGoValueStringAndIntConversion(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"time echoes as php writes a datetime", `echo $t;`, instant.Format(time.DateTime)},
		{"interpolation uses the same path", `echo "{$t}";`, instant.Format(time.DateTime)},
		{"a named integer echoes its name", `echo $t->month();`, instant.Month().String()},
		{"a named integer counts as its value", `echo $t->month() + 1;`, "9"},
		{"a duration echoes as Go writes it", `echo $t->sub($t->add("-90m"));`, (90 * time.Minute).String()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := runInstant(t, test.src); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

// runBindingWithStdlib is runBinding with the standard library registered, for
// scripts that need count() or var_dump() to observe a binding's return value.
func runBindingWithStdlib(t *testing.T, name string, fn any, src string) (string, error) {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	rt.RegisterFunc(name, fn)
	runErr := rt.Run(program)
	return out.String(), runErr
}

func TestInvokeBindingParsesDurationString(t *testing.T) {
	t.Parallel()
	out, err := runBinding(t, "millis", func(duration time.Duration) int64 {
		return duration.Milliseconds()
	}, `<?php echo millis("250ms");`)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != "250" {
		t.Fatalf("got %q, want %q", out, "250")
	}
}

// Every throwable a catch clause can bind answers the Throwable method set,
// whether it came from a thrown Exception, a binding that returned an error,
// or a panic converted at the host boundary.
func TestThrowableMethods(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fn   any
		src  string
		want string
	}{
		{
			name: "error returned by a binding",
			fn:   func(v any) (any, error) { return nil, errProbe },
			src:  `<?php try { boom("x"); } catch (Throwable $e) { echo $e->getMessage(); }`,
			want: "probe failed",
		},
		{
			name: "panic converted at the host boundary",
			fn:   func(v any) any { panic("exploded") },
			src:  `<?php try { boom("x"); } catch (Throwable $e) { echo $e->getMessage(); }`,
			want: "host panic in func(interface {}) interface {}: exploded",
		},
		{
			name: "code defaults to zero",
			fn:   func(v any) (any, error) { return nil, errProbe },
			src:  `<?php try { boom("x"); } catch (Throwable $e) { echo $e->getCode(); }`,
			want: "0",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := runBinding(t, "boom", test.fn, test.src)
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if out != test.want {
				t.Fatalf("got %q, want %q", out, test.want)
			}
		})
	}
}

var errProbe = probeError("probe failed")

type probeError string

func (e probeError) Error() string { return string(e) }

// A thrown Exception reports its code. The Throwable fallback supplies zero
// for a bare Go error. This needs the standard library, which registers the
// Exception class.
func TestThrownExceptionKeepsItsCode(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php try { throw new Exception("m", 7); } catch (Throwable $e) { echo $e->getMessage() . ":" . $e->getCode(); }`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	if err := rt.Run(program); err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.String() != "m:7" {
		t.Fatalf("got %q, want %q", out.String(), "m:7")
	}
}

// The argument check refuses an argument that converts to no declared
// parameter type before reflect.Value.Call sees it, as a PHP TypeError naming
// the function, the position and the types involved. A host panic a script
// cannot distinguish from a binding bug never surfaces.
func TestInvokeUnconvertibleArgument(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		fn   any
		src  string
		want string
	}{
		{
			name: "array for an int parameter",
			fn:   func(s string, limit int64) string { return s },
			src:  `<?php try { shout("a", array()); } catch (Throwable $e) { echo $e->getMessage(); }`,
			want: "shout(): Argument #2 must be of type int, array given",
		},
		{
			name: "int for a callable parameter",
			fn:   func(s string, out ...func(any)) string { return s },
			src:  `<?php try { shout("a", 1); } catch (Throwable $e) { echo $e->getMessage(); }`,
			want: "shout(): Argument #2 must be of type callable, int given",
		},
		{
			// The injected runtime context sits ahead of the script's
			// arguments and does not count towards the reported position.
			name: "position skips an injected context",
			fn:   func(ctx context.Context, s string, limit int64) string { return s },
			src:  `<?php try { shout("a", array()); } catch (Throwable $e) { echo $e->getMessage(); }`,
			want: "shout(): Argument #2 must be of type int, array given",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, err := runBinding(t, "shout", test.fn, test.src)
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if out != test.want {
				t.Fatalf("got %q, want %q", out, test.want)
			}
		})
	}
}

// Calling a function no table knows reports the condition as the flatstack
// engine does. The VM would say "cannot call nil".
func TestUndefinedFunctionMessage(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(`<?php nope();`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var out strings.Builder
	runErr := testutil.Runtime(t, &out, runner.Options{}).Run(program)
	if runErr == nil {
		t.Fatal("want an error, got nil")
	}
	if !strings.Contains(runErr.Error(), "call to undefined function nope()") {
		t.Fatalf("err = %v", runErr)
	}
}

// The stub installed for an unknown name must not outlive the declaration of a
// function by that name. Registering one moves the function-table generation.
// That rebuilds the evaluation environment, and the stub in it.
func TestUndefinedFunctionStubIsNotSticky(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})

	// The runtime compiles and runs the call site while the name is unknown.
	// The environment holds the stub before the declaration below runs.
	miss, err := parser.Parse(`<?php try { greet(); } catch (Throwable $e) { echo "undefined\n"; }`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(miss); err != nil {
		t.Fatalf("run: %v", err)
	}

	declared, err := parser.Parse("<?php function greet() { return \"hi\"; } echo greet(), \"\\n\";")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(declared); err != nil {
		t.Fatalf("run: %v", err)
	}

	// A host binding registered after the miss resolves for the same reason.
	rt.RegisterFunc("shout", func(s string) string { return s })
	shout, err := parser.Parse(`<?php echo shout("ho"), "\n";`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := rt.Run(shout); err != nil {
		t.Fatalf("run: %v", err)
	}

	if got, want := out.String(), "undefined\nhi\nho\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
