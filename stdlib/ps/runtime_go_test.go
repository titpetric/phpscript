package ps_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/modelutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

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

func TestRegisterGo(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, &strings.Builder{}, runner.Options{})
	stdlib.Register(rt)
	if rt.FunctionExists(`Runtime\Go\make`) {
		t.Fatal("the go bindings are installed before anything imported them")
	}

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
	for _, name := range modelutil.GoTypeNames() {
		if _, ok := rt.LookupConstructor(`Runtime\Go\` + name); !ok {
			t.Errorf(`Runtime\Go\%s is in no class table`, name)
		}
	}
}

func TestGoBuiltinEnvironment(t *testing.T) {
	t.Parallel()
	goOutput(t, "<?php\nimport \"fmt\";\necho getenv(\"PHPS_GO_RUNTIME_TEST_UNSET_9C1\") ?? \"empty\";\n", "empty")
	goOutput(t, "<?php\nimport \"fmt\";\necho numcpu() >= 1 ? \"cpus\" : \"none\";\n", "cpus")
}

func TestGoBareNames(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
import "fmt";

$s = append(make([]string, 0, 2), "a");
echo len($s), cap($s), $s[0], int8(300), "\n";
`, "12a44\n")
	goOutput(t, `<?php
import "fmt";

class User
{
	public $name = "ada";
}

$users = append(make([]User, 1), new User());
echo len($users), $users[1]->name, "\n";
`, "2ada\n")
	goOutput(t, `<?php
import "fmt";

echo Runtime\Go\len(make("[]int", 2)), "\n";
`, "2\n")
	goOutput(t, `<?php
import "fmt";

$n = 300;
echo int8(300) == int8($n) ? "agree" : "differ", "\n";
`, "agree\n")
	goOutput(t, `<?php
import "fmt";

echo min(3, 1, 2), Runtime\Go\min(3, 1, 2), \min([3, 1, 2]), "\n";
`, "111\n")
}

func TestGoSlices(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
import "fmt";

$s = make("[]string", 0, 3);
echo len($s), ",", cap($s), "\n";
$s = append($s, "a", "b");
echo len($s), ",", cap($s), "\n";
foreach ($s as $i => $v) { echo $i, "=", $v, " "; }
echo "\n";
foreach (make("[]int64", 2) as $v) { echo $v, ";"; }
echo "\n";
foreach (make("[][]int", 1) as $v) { echo len($v), ";"; }
echo "\n";
$w = make("[]int8", 1);
$w[0] = 300;
var_dump($w[0]);
`, "0,3\n2,3\n0=a 1=b \n0;0;\n0;\nint8(44)\n")
}

func TestGoArrays(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
import "fmt";

$a = [1, 2];
$b = append($a, 3);
echo count($a), ":", count($b), ":", implode(",", $b), "\n";
$c = append(null, "x");
echo count($c), ":", implode(",", $c), "\n";
echo len("héllo"), ",", len([1, 2, 3]), ",", len(null), "\n";
`, "2:3:1,2,3\n1:x\n6,3,0\n")
}

func TestGoConversions(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
import "fmt";

echo int8(300), " ", uint8(-1), " ", int64("12"), " ", string(5), " ", int32(2147483648), "\n";
echo float32(0.1) == 0.1 ? "same" : "narrowed", "\n";
echo int64(), ",", (new Runtime\Go\int64(5)) + 1, ",", bool("0") ? "t" : "f", "\n";
var_dump(class_exists('Runtime\Go\int64'));
`, "44 255 12 5 -2147483648\nnarrowed\n0,6,f\nbool(true)\n")
}

func TestGoCollections(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
import "fmt";

$dst = make("[]string", 2);
echo copy($dst, ["a", "b", "c"]), ":";
foreach ($dst as $v) { echo $v; }
echo "\n";
$a = {"x": 1, "y": 2};
delete($a, "x");
echo count($a), ":", $a["y"], "\n";
clear($a);
echo count($a), "\n";
clear($dst);
foreach ($dst as $v) { echo "[", $v, "]"; }
echo "\n";
`, "2:ab\n1:2\n0\n[][]\n")
}

func TestGoPrinting(t *testing.T) {
	t.Parallel()
	goOutput(t, `<?php
import "fmt";

echo min(3, 1, 2), max(3, 1, 2), "\n";
println("a", 1);
print("b", 2);
echo "\n";
try {
	panic("boom");
} catch (RuntimeException $e) {
	echo "caught: ", $e->getMessage(), "\n";
}
`, "13\na 1\nb2\ncaught: panic: boom\n")
}

func TestGoRefusals(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, src, want string }{
		{"make type", `$x = make("int", 1);`, "make takes a slice type"},
		{"make length", `$x = make("[]int", 3, 1);`, "make no []int"},
		{"append shape", `$x = append("text", 1);`, "cannot append to a string"},
		{"len shape", `$x = len(new stdClass());`, "has no length"},
		{"cap shape", `$x = cap(1);`, "has no capacity"},
		{"copy shape", `$x = copy(1, [1]);`, "cannot copy into"},
		{"delete shape", `delete(1, "k");`, "cannot delete from"},
		{"clear shape", `clear("text");`, "cannot clear"},
		{"min empty", `$x = min();`, "at least one value"},
		{"convert arity", `$x = int64(1, 2);`, "one value and no more"},
	} {
		_, err := goRun(t, "<?php\nimport \"fmt\";\n"+test.src)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s = %v, want %s", test.name, err, test.want)
		}
	}
}
