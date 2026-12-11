package formatter_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/formatter"
	"github.com/titpetric/phpscript/model"
)

func TestCoalesceAndWordOperatorsKeepTheirSpelling(t *testing.T) {
	t.Parallel()
	in := "<?php\n$a ??= 1;\n$b = $c ?? $d ?? 0;\n$e['k'] ??= 5;\n$f = $g and $h;\n$i = 1 <=> 2;\n$j = $k xor $l;\n$m = $n or $o;\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range strings.Split(strings.TrimPrefix(in, "<?php\n"), "\n") {
		if want != "" && !strings.Contains(out, want+"\n") {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestQuoteStyleOfStringLiteralsIsKept(t *testing.T) {
	t.Parallel()
	in := "<?php\n$html = '<span class=\"ok\">OK</span>';\n$row = \"row $index\";\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`$html = '<span class="ok">OK</span>';`,
		`$row = "row $index";`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestSyntheticStringLiteralAvoidsInterpolation(t *testing.T) {
	t.Parallel()
	prog := &model.Program{Stmts: []model.Stmt{
		&model.Echo{Args: []model.Expr{&model.Lit{Value: `$var "quoted"`}}},
	}}
	out := formatter.Print(prog, formatter.Options{})
	if !strings.Contains(out, `echo '$var "quoted"';`) {
		t.Fatalf("unexpected quoting:\n%s", out)
	}
}

func TestFirstClassCallableSyntaxPreserved(t *testing.T) {
	t.Parallel()
	in := `<?php
$fn = greet(...);
$len = strlen(...);
$shout = Greeter::shout(...);
$dynamicStatic = Greeter::$pick(...);
$method = $obj->method(...);
$dynamicMethod = $obj->$pick(...);
$braced = $obj->{$pick}(...);
$again = $closure(...);
$indexed = $handlers[0](...);
`
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`$fn = greet(...);`,
		`$len = strlen(...);`,
		`$shout = Greeter::shout(...);`,
		`$dynamicStatic = Greeter::$pick(...);`,
		`$method = $obj->method(...);`,
		`$dynamicMethod = $obj->$pick(...);`,
		`$braced = $obj->$pick(...);`,
		`$again = $closure(...);`,
		`$indexed = $handlers[0](...);`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("first-class callable syntax %q changed:\n%s", want, out)
		}
	}
}

func TestFirstClassCallableIsNotACall(t *testing.T) {
	t.Parallel()
	out, err := formatter.Source("<?php\n$a = greet();\n$b = greet(...);\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "$a = greet();") || !strings.Contains(out, "$b = greet(...);") {
		t.Fatalf("call and callable did not stay distinct:\n%s", out)
	}
}

func TestGoBuiltinCallKeepsItsSpelling(t *testing.T) {
	t.Parallel()
	in := "<?php\n\nimport \"fmt\";\n\n$s = make([]int64, 0, 10);\n$s = append($s, int64($n));\necho len($s), cap($s);\n"
	want := "<?php\n\nimport \"fmt\"\n\n$s = make([]int64, 0, 10)\n$s = append($s, int64($n))\necho len($s), cap($s)\n"
	out, err := formatter.Source(in)
	if err != nil {
		t.Fatal(err)
	}
	if out != want {
		t.Fatalf("formatting a go builtin produced:\n%s\nwant:\n%s", out, want)
	}
}
