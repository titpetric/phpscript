package parser_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
)

func goCall(t *testing.T, src string) *model.Call {
	t.Helper()
	prog := mustParse(t, src)
	last := prog.Stmts[len(prog.Stmts)-1]
	if fn, ok := last.(*model.FuncDecl); ok {
		last = fn.Body[len(fn.Body)-1]
	}
	stmt, ok := last.(*model.ExprStmt)
	if !ok {
		t.Fatalf("%s: last statement is a %T, want an expression", src, last)
	}
	call, ok := stmt.X.(*model.Call)
	if !ok {
		t.Fatalf("%s: the expression is a %T, want a call", src, stmt.X)
	}
	return call
}

func TestGoRuntimeBinding(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, name, fallback string }{
		{"<?php\nimport \"fmt\";\nmake(1);", `Runtime\Go\make`, "make"},
		{"<?php\nimport \"fmt\";\nint64($n);", `Runtime\Go\int64`, "int64"},
		{"<?php\nmake(1);", "make", ""},
		{"<?php\nimport \"fmt\";\nstrlen(1);", "strlen", ""},
		{"<?php\nuse Runtime\\Router;\nmake(1);", "make", ""},
		{"<?php\nnamespace App;\nfunction f() { make(1); }", `App\make`, "make"},
		{"<?php\nnamespace App;\nimport \"fmt\";\nfunction f() { make(1); }", `Runtime\Go\make`, "make"},
		{"<?php\nimport \"fmt\";\nMAKE(1);", "MAKE", ""},
		{"<?php\nimport \"fmt\";\n\\make(1);", "make", ""},
	} {
		call := goCall(t, test.src)
		if call.Name != test.name || call.Fallback != test.fallback {
			t.Errorf("%q = %s / %s, want %s / %s", test.src, call.Name, call.Fallback, test.name, test.fallback)
		}
	}
}

func TestGoRuntimeFold(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		src  string
		want any
	}{
		{"int64(0)", int64(0)},
		{"int8(300)", int8(44)},
		{"uint8(-1)", uint8(255)},
		{"float64(-1.5)", float64(-1.5)},
		{"int64((7))", int64(7)},
		{"int32(2147483648)", int32(-2147483648)},
		{"float64(3)", float64(3)},
		{"float32(0.5)", float32(0.5)},
		{"string('x')", "x"},
		{"any('x')", "x"},
		{"rune(65)", int32(65)},
	} {
		src := "<?php\nimport \"fmt\";\n$x = " + test.src + ";"
		value := mustParse(t, src).Stmts[1].(*model.Assign).Value
		lit, ok := value.(*model.Lit)
		if !ok {
			t.Errorf("%s compiled to a %T, want a literal", test.src, value)
			continue
		}
		if lit.Value != test.want {
			t.Errorf("%s = %#v, want %#v", test.src, lit.Value, test.want)
		}
	}

	lit := mustParse(t, "<?php\nimport \"fmt\";\n$x = string('x');").Stmts[1].(*model.Assign).Value.(*model.Lit)
	if lit.Raw != "'x'" {
		t.Errorf("the folded literal reads %q, want the source spelling", lit.Raw)
	}

	for _, src := range []string{
		`int64("12")`, `int64(1.5)`, `int64($n)`, `int64()`, `int64(1, 2)`, `int64(...)`,
		`len("abc")`, `make("[]int", 1)`,
	} {
		call := goCall(t, "<?php\nimport \"fmt\";\n"+src+";")
		if call.Fallback == "" {
			t.Errorf("%s compiled to a call to %s, want the go binding", src, call.Name)
		}
	}
}

func TestGoRuntimeMakeType(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, value, raw string }{
		{"<?php\nimport \"fmt\";\nmake([]string, 0, 10);", "[]string", "[]string"},
		{"<?php\nimport \"fmt\";\nmake([][]int64, 1);", "[][]int64", "[][]int64"},
		{"<?php\nimport \"fmt\";\nmake([]User, 1);", "[]User", "[]User"},
		{"<?php\nnamespace App;\nimport \"fmt\";\nfunction f() { make([]User, 1); }", `[]App\User`, "[]User"},
		{"<?php\nimport \"fmt\";\nmake([]\\Other\\User, 1);", `[]Other\User`, `[]Other\User`},
		{"<?php\nimport \"fmt\";\nuse Other\\User;\nmake([]User, 1);", `[]Other\User`, "[]User"},
		{`<?php` + "\nimport \"fmt\";\nmake(\"[]string\", 1);", "[]string", `"[]string"`},
	} {
		call := goCall(t, test.src)
		if call.Name != `Runtime\Go\make` {
			t.Errorf("%q calls %s, want the make binding", test.src, call.Name)
			continue
		}
		lit, ok := call.Args[0].(*model.Lit)
		if !ok {
			t.Errorf("%q: the type argument is a %T, want a literal", test.src, call.Args[0])
			continue
		}
		if lit.Value != test.value || lit.Raw != test.raw {
			t.Errorf("%q = %q / %q, want %q / %q", test.src, lit.Value, lit.Raw, test.value, test.raw)
		}
	}

	call := goCall(t, "<?php\nimport \"fmt\";\nmake([]int, count($a), 2 * $n);")
	if len(call.Args) != 3 {
		t.Errorf("make([]int, count($a), 2 * $n) took %d arguments, want 3", len(call.Args))
	}

	for _, src := range []string{"make([], 1);", "make([]$type, 1);", "make([]int 1);"} {
		if _, err := parser.Parse("<?php\nimport \"fmt\";\n" + src); err == nil {
			t.Errorf("%s parsed, want an error", src)
		}
	}
}

func TestGoRuntimeSliceHint(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, params, returns string }{
		{"function f([]int64 $a): []float64 {}", "[]int64", "[]float64"},
		{"function f([][]string $a): []Row {}", "[][]string", "[]Row"},
		{"function f(?[]int $a) {}", "?[]int", ""},
		{"function f([]\\Other\\Row $a) {}", `[]\Other\Row`, ""},
		{"function f(array $a): string {}", "array", "string"},
	} {
		fn := mustParse(t, "<?php\nimport \"fmt\";\n"+test.src).Stmts[1].(*model.FuncDecl)
		if fn.Params[0].Type != test.params || fn.ReturnType != test.returns {
			t.Errorf("%s = %q / %q, want %q / %q", test.src, fn.Params[0].Type, fn.ReturnType, test.params, test.returns)
		}
	}

	class := mustParse(t, "<?php\nimport \"fmt\";\nclass Totals { public []int64 $counts; }").Stmts[1].(*model.ClassDecl)
	if class.Fields[0].Type != "[]int64" {
		t.Errorf("the property reads %q, want []int64", class.Fields[0].Type)
	}

	if _, err := parser.Parse("<?php\nfunction f([]int $a) {}"); err == nil {
		t.Error("a slice hint parsed in a file that imported nothing")
	}
}

func TestGoRuntimeSelectorHint(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, params, returns string }{
		{"function f(http.Request $r): http.ResponseWriter {}", "http.Request", "http.ResponseWriter"},
		{"function f([]http.Request $rs): []http.Cookie {}", "[]http.Request", "[]http.Cookie"},
		{"function f(*http.Request $r): *http.Cookie {}", "*http.Request", "*http.Cookie"},
		{"function f([]*http.Request $rs) {}", "[]*http.Request", ""},
	} {
		fn := mustParse(t, "<?php\nimport \"fmt\";\n"+test.src).Stmts[1].(*model.FuncDecl)
		if fn.Params[0].Type != test.params || fn.ReturnType != test.returns {
			t.Errorf("%s = %q / %q, want %q / %q", test.src, fn.Params[0].Type, fn.ReturnType, test.params, test.returns)
		}
	}

	if _, err := parser.Parse("<?php\nfunction f(http.Request $r) {}"); err == nil {
		t.Error("a dotted hint parsed in a file that imported nothing")
	}
	if _, err := parser.Parse("<?php\nfunction f(*http.Request $r) {}"); err == nil {
		t.Error("a pointer hint parsed in a file that imported nothing")
	}
}

func goLitExpr(t *testing.T, src string) model.Expr {
	t.Helper()
	prog := mustParse(t, "<?php\nimport \"fmt\";\n$x = "+src+";")
	switch last := prog.Stmts[len(prog.Stmts)-1].(type) {
	case *model.Assign:
		return last.Value
	case *model.ExprStmt:
		return last.X.(*model.AssignExpr).Value
	}
	t.Fatalf("the last statement is no assignment")
	return nil
}

func TestGoLiteralParsing(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		src   string
		isMap bool
		key   string
		val   string
		items int
	}{
		{"[1, 2, 3]", false, "", "", 3},
		{"[]", false, "", "", 0},
		{"{\"a\": 1}", true, "", "", 1},
		{"{}", true, "", "", 0},
		{"[]string{\"a\"}", false, "", "[]string", 1},
		{"map[string]int{\"a\": 1}", true, "string", "int", 1},
		{"[][]string{[]string{\"a\"}}", false, "", "[][]string", 1},
		{"[][]string{{\"a\"}}", false, "", "[][]string", 1},
		{"[][]{{\"a\"}}", false, "", "[][]", 1},
		{"[]{1, 2}", false, "", "[]", 2},
		{"map[string][]int{\"a\": [1]}", true, "string", "[]int", 1},
		{"map[string][]int{\"a\": {1}}", true, "string", "[]int", 1},
		{"map[string]map[string]int{\"a\": {\"b\": 1}}", true, "string", "map[string]int", 1},
		{"[]map[string]int{{\"a\": 1}}", false, "", "[]map[string]int", 1},
	} {
		lit, ok := goLitExpr(t, test.src).(*model.GoLit)
		if !ok {
			t.Errorf("%s: the literal is no GoLit", test.src)
			continue
		}
		if lit.Map != test.isMap || lit.KeyType != test.key || lit.ValType != test.val || len(lit.Items) != test.items {
			t.Errorf("%s = %+v, want map=%v key=%q val=%q items=%d", test.src, lit, test.isMap, test.key, test.val, test.items)
		}
	}

	for _, src := range []string{"array(1, 2)", "[1 => 2]", "{\"a\"}", "[]any{{1}}", "map[string]any{\"a\": {1}}"} {
		if _, err := parser.Parse("<?php\nimport \"fmt\";\n$a = " + src + ";"); err == nil {
			t.Errorf("%s parsed, want an error", src)
		}
	}

	if _, ok := goLitExpr(t, "[1, 2]").(*model.GoLit); !ok {
		t.Error("[1, 2] under the import read no GoLit")
	}
	prog := mustParse(t, "<?php\n$x = [1, 2];\n")
	phpLit := prog.Stmts[len(prog.Stmts)-1].(*model.Assign).Value
	if _, ok := phpLit.(*model.ArrayLit); !ok {
		t.Errorf("a php file read [1, 2] as %T, want an ArrayLit", phpLit)
	}
}

func TestGoPointerParsing(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		src  string
		want func(model.Expr) bool
	}{
		{"$p = &$a;", func(e model.Expr) bool { _, ok := e.(*model.AddrOf); return ok }},
		{"$v = *$p;", func(e model.Expr) bool { _, ok := e.(*model.Deref); return ok }},
		{"$q = &$a[1];", func(e model.Expr) bool { _, ok := e.(*model.AddrOf); return ok }},
	} {
		value := mustParse(t, "<?php\nimport \"fmt\";\n"+test.src).Stmts[1].(*model.Assign).Value
		if !test.want(value) {
			t.Errorf("%s = %T", test.src, value)
		}
	}

	target := mustParse(t, "<?php\nimport \"fmt\";\n*$p = 2;").Stmts[1].(*model.Assign).Target
	if _, ok := target.(*model.Deref); !ok {
		t.Errorf("*$p = 2 assigns through a %T", target)
	}

	if _, err := parser.Parse("<?php\nimport \"fmt\";\n$p = &f();"); err == nil {
		t.Error("&f() parsed, want an error")
	}

	ref := mustParse(t, "<?php\n$p = &$a;").Stmts[0].(*model.Assign).Value
	if _, ok := ref.(*model.Ref); !ok {
		t.Errorf("a php file read `&$a` as a %T, want a Ref", ref)
	}
	bin := mustParse(t, "<?php\n$v = 2 * $p;").Stmts[0].(*model.Assign).Value
	if b, ok := bin.(*model.Binary); !ok || b.Op != "*" {
		t.Errorf("a php file read `2 * $p` as a %T, want a product", bin)
	}
}

func TestParseFileOptionsGoRuntime(t *testing.T) {
	for _, opts := range []parser.Options{{GoRuntime: true}, {}} {
		prog, err := parser.ParseFileOptions("x.php", `<?php import "strings"; echo strings.ToUpper("go");`, opts)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		use, ok := prog.Stmts[0].(*model.Use)
		if !ok || len(use.Imports) != 1 || use.Imports[0].Package != "strings" {
			t.Fatalf("no import statement in the parse tree: %#v", prog.Stmts)
		}
	}
}

func TestParseGoCatch(t *testing.T) {
	for _, src := range []string{
		`<?php try { throw "x"; } catch (error $e) { echo $e; }`,
		`<?php try { throw "x"; } catch (\error $e) { echo $e; }`,
		`<?php try { throw "x"; } catch ($e) { echo $e; }`,
	} {
		if _, err := parser.ParseFileOptions("x.php", src, parser.Options{GoRuntime: true}); err != nil {
			t.Errorf("parse %q: %v", src, err)
		}
	}
	if _, err := parser.ParseFileOptions("x.php", `<?php try {} catch (Exception $e) {}`, parser.Options{GoRuntime: true}); err == nil {
		t.Error("the go runtime parsed a catch clause naming Exception")
	}
	for _, src := range []string{
		`<?php try {} catch (Exception $e) {}`,
		`<?php import "fmt"; try {} catch (Exception $e) {}`,
	} {
		if _, err := parser.ParseFileOptions("x.php", src, parser.Options{}); err != nil {
			t.Errorf("php runtime parse %q: %v", src, err)
		}
	}
}

func TestParseGoStrictEquality(t *testing.T) {
	for _, op := range []string{"===", "!=="} {
		src := `<?php $a = 1 == 1;`
		src = strings.ReplaceAll(src, "==", op)
		if _, err := parser.ParseFileOptions("x.php", src, parser.Options{GoRuntime: true}); err == nil {
			t.Errorf("the go runtime parsed %s", op)
		}
		if _, err := parser.ParseFileOptions("x.php", src, parser.Options{}); err != nil {
			t.Errorf("the php runtime refused %s: %v", op, err)
		}
	}
}
