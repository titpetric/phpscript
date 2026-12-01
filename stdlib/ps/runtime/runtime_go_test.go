package runtime_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/modelutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// goRun executes src on a runtime with the default surface, which the import
// extends: Run installs the bindings the source opted into.
func goRun(t *testing.T, src string) (string, error) {
	t.Helper()
	var out strings.Builder
	rt := testutil.Runtime(t, &out, runner.Options{})
	stdlib.Register(rt)
	program, err := rt.Load(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	err = rt.Run(program)
	return out.String(), err
}

// goOutput runs src and pins its echoed output, the view of go's semantics
// available to a script: a length, a capacity, a conversion result.
func goOutput(t *testing.T, src, want string) {
	t.Helper()
	out, err := goRun(t, src)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// TestRegisterGo pins the opt-in: a runtime answers none of go's names until a
// program imports the namespace. That keeps them out of function_exists and the
// generated reference. After the import, every name the tables hold resolves
// qualified; no name resolves bare. Binding the short name is the parser's job,
// per file.
func TestRegisterGo(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, &strings.Builder{}, runner.Options{})
	stdlib.Register(rt)
	if rt.FunctionExists(`Runtime\Go\make`) {
		t.Fatal("the go bindings are installed before anything imported them")
	}

	// What answers bare before the import: php's min, max and copy. The
	// import may add no name to this set.
	bare := map[string]bool{}
	for _, name := range modelutil.GoBuiltinNames() {
		bare[name] = rt.FunctionExists(name)
	}

	if !rt.UseNamespace(modelutil.GoNamespace) {
		t.Fatal("the import installed nothing")
	}
	for _, name := range modelutil.GoBuiltinNames() {
		if !rt.FunctionExists(`Runtime\Go\` + name) {
			t.Errorf(`Runtime\Go\%s does not resolve after the import`, name)
		}
		if rt.FunctionExists(name) != bare[name] {
			t.Errorf("%s resolves bare after the import: binding the short name is the parser's job", name)
		}
	}
	// A go type is a class as well as a conversion: `new Go\int64(5)` allocates
	// through the constructor and class_exists reads the same table.
	for _, name := range modelutil.GoTypeNames() {
		if _, ok := rt.LookupConstructor(`Runtime\Go\` + name); !ok {
			t.Errorf(`Runtime\Go\%s is in no class table`, name)
		}
	}
}

// TestGoBuiltinEnvironment covers the two builtins that reach the process:
// getenv answers null for an unset name and numcpu answers runtime.NumCPU.
func TestGoBuiltinEnvironment(t *testing.T) {
	t.Parallel()
	goOutput(t, "<?php\nuse Runtime\\Go;\necho getenv(\"PHPS_GO_RUNTIME_TEST_UNSET_9C1\") ?? \"empty\";\n", "empty")
	goOutput(t, "<?php\nuse Runtime\\Go;\necho numcpu() >= 1 ? \"cpus\" : \"none\";\n", "cpus")
}

// TestGoBareNames covers the import's purpose: the builtins read as go writes
// them, without a namespace in the source. A leading separator and the case of
// the namespace are php's to ignore; php's own name wins where php defines one.
func TestGoBareNames(t *testing.T) {
	t.Parallel()
	for _, use := range []string{"use Runtime\\Go;", "use \\runtime\\go;"} {
		goOutput(t, "<?php\n"+use+`
$s = append(make([]string, 0, 2), "a");
echo len($s), cap($s), $s[0], int8(300), "\n";
`, "12a44\n")
	}
	// A class is an element type too. php holds an object in a value of any
	// type, the element the slice holds and the one make zeroes it with.
	goOutput(t, `<?php
use Runtime\Go;

class User
{
	public $name = "ada";
}

$users = append(make([]User, 1), new User());
echo len($users), $users[1]->name, "\n";
`, "2ada\n")
	// `use function Ns\f;` imports the one name php says it does. The install
	// reads the namespace of the symbol and the binding resolves; the
	// rest of go's builtins stay unbound and a qualified call reaches them.
	goOutput(t, `<?php
use function Runtime\Go\make;

echo Runtime\Go\len(make("[]int", 2)), "\n";
`, "2\n")
	// The parser folds a conversion of a literal and the binding converts the
	// same value at run time. Both read one table and both answer the same.
	goOutput(t, `<?php
use Runtime\Go;

$n = 300;
echo int8(300) == int8($n) ? "agree" : "differ", "\n";
`, "agree\n")
	// A bare min is go's in an importing file, which reads values where php's
	// reads an array, and `\min` is php's. Both spellings answer in one file:
	// the import binds the name and the leading separator escapes it.
	goOutput(t, `<?php
use Runtime\Go;

echo min(3, 1, 2), Runtime\Go\min(3, 1, 2), \min([3, 1, 2]), "\n";
`, "111\n")
}

// TestGoSlices covers make, append, len and cap across a go slice: the length
// and the capacity are those make allocated, and append fills within the
// capacity. A foreach reads the slice back by index. A slice of a sized width
// holds typed values; an element reads back with the width.
func TestGoSlices(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
use Runtime\Go;

$s = Go\make("[]string", 0, 3);
echo Go\len($s), ",", Go\cap($s), "\n";
$s = Go\append($s, "a", "b");
echo Go\len($s), ",", Go\cap($s), "\n";
foreach ($s as $i => $v) { echo $i, "=", $v, " "; }
echo "\n";
foreach (Go\make("[]int64", 2) as $v) { echo $v, ";"; }
echo "\n";
foreach (Go\make("[][]int", 1) as $v) { echo Go\len($v), ";"; }
echo "\n";
$w = Go\make("[]int8", 1);
$w[0] = 300;
var_dump($w[0]);
`, "0,3\n2,3\n0=a 1=b \n0;0;\n0;\nint8(44)\n")
}

// TestGoArrays covers the same builtins over the go runtime's literals: a
// bracketed literal is a []any and append answers the slice it grew, a null
// is go's empty slice, and len is go's, which counts a string's bytes.
func TestGoArrays(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
use Runtime\Go;

$a = [1, 2];
$b = Go\append($a, 3);
echo count($a), ":", count($b), ":", implode(",", $b), "\n";
$c = Go\append(null, "x");
echo count($c), ":", implode(",", $c), "\n";
echo Go\len("héllo"), ",", Go\len([1, 2, 3]), ",", Go\len(null), "\n";
`, "2:3:1,2,3\n1:x\n6,3,0\n")
}

// TestGoConversions covers a builtin type's conversion: php reduces the value
// and go's width truncates it, leaving int8(300) at 44. A type is a class too,
// a missing argument is the zero value, and float32 is the width that loses
// precision.
func TestGoConversions(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
use Runtime\Go;

echo Go\int8(300), " ", Go\uint8(-1), " ", Go\int64("12"), " ", Go\string(5), " ", Go\int32(2147483648), "\n";
echo Go\float32(0.1) == 0.1 ? "same" : "narrowed", "\n";
echo Go\int64(), ",", (new Go\int64(5)) + 1, ",", Go\bool("0") ? "t" : "f", "\n";
var_dump(class_exists('Runtime\Go\int64'));
`, "44 255 12 5 -2147483648\nnarrowed\n0,6,f\nbool(true)\n")
}

// TestGoCollections covers copy, delete and clear: copy stops at the shorter of
// the two and converts into the element type; delete and clear read a go map; a
// cleared slice keeps its length.
func TestGoCollections(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
use Runtime\Go;

$dst = Go\make("[]string", 2);
echo Go\copy($dst, ["a", "b", "c"]), ":";
foreach ($dst as $v) { echo $v; }
echo "\n";
$a = {"x": 1, "y": 2};
Go\delete($a, "x");
echo count($a), ":", $a["y"], "\n";
Go\clear($a);
echo count($a), "\n";
Go\clear($dst);
foreach ($dst as $v) { echo "[", $v, "]"; }
echo "\n";
`, "2:ab\n1:2\n0\n[][]\n")
}

// TestGoPrinting covers min, max, print, println and panic. go's print writes
// to the stream echo writes to, not to stderr. A panic is the exception a php
// catch can see.
func TestGoPrinting(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
use Runtime\Go;

echo Go\min(3, 1, 2), Go\max(3, 1, 2), "\n";
Go\println("a", 1);
Go\print("b", 2);
echo "\n";
try {
	Go\panic("boom");
} catch (RuntimeException $e) {
	echo "caught: ", $e->getMessage(), "\n";
}
`, "13\na 1\nb2\ncaught: panic: boom\n")
}

// TestGoRefusals pins the refusals of each binding and the message naming the
// supported shape: a width php renders no value of, a value without length, a
// shape nothing appends to.
func TestGoRefusals(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, src, want string }{
		{"make type", `$x = Go\make("int", 1);`, "make takes a slice type"},
		{"make length", `$x = Go\make("[]int", 3, 1);`, "make no []int"},
		{"append shape", `$x = Go\append("text", 1);`, "cannot append to a string"},
		{"len shape", `$x = Go\len(new stdClass());`, "has no length"},
		{"cap shape", `$x = Go\cap(1);`, "has no capacity"},
		{"copy shape", `$x = Go\copy(1, [1]);`, "cannot copy into"},
		{"delete shape", `Go\delete(1, "k");`, "cannot delete from"},
		{"clear shape", `Go\clear("text");`, "cannot clear"},
		{"min empty", `$x = Go\min();`, "at least one value"},
		{"convert arity", `$x = Go\int64(1, 2);`, "one value and no more"},
	} {
		_, err := goRun(t, "<?php\nuse Runtime\\Go;\n"+test.src)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s = %v, want %s", test.name, err, test.want)
		}
	}
}
