package parser

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
)

// goCall returns the call the last statement of src compiled to. A namespaced
// file declares functions alone, and the statement then comes out of the last
// declaration.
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

// TestGoRuntimeBinding covers the names the import binds and the names it
// leaves alone. A bare go builtin binds in an importing file; no other name
// does. The call keeps the source's spelling as its fallback, the name php
// would have resolved, and the name the formatter prints.
func TestGoRuntimeBinding(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, name, fallback string }{
		{"<?php\nuse Runtime\\Go;\nmake(1);", `Runtime\Go\make`, "make"},
		{"<?php\nuse Runtime\\Go;\nint64($n);", `Runtime\Go\int64`, "int64"},
		// A bare name no import binds stays php's, with or without a namespace.
		{"<?php\nmake(1);", "make", ""},
		{"<?php\nuse Runtime\\Go;\nstrlen(1);", "strlen", ""},
		{"<?php\nuse Runtime\\Router;\nmake(1);", "make", ""},
		{"<?php\nnamespace App;\nfunction f() { make(1); }", `App\make`, "make"},
		// The import wins over the enclosing namespace, as php reads an
		// imported name. A leading separator and the case of the namespace
		// are php's to ignore.
		{"<?php\nnamespace App;\nuse Runtime\\Go;\nfunction f() { make(1); }", `Runtime\Go\make`, "make"},
		{"<?php\nuse \\runtime\\GO;\nmake(1);", `Runtime\Go\make`, "make"},
		{"<?php\nuse Runtime\\Go as G;\nmake(1);", `Runtime\Go\make`, "make"},
		// go spells its builtins one way. A file that writes another asked php
		// for the name. A qualified call took the other path.
		{"<?php\nuse Runtime\\Go;\nMAKE(1);", "MAKE", ""},
		{"<?php\nuse Runtime\\Go;\n\\make(1);", "make", ""},
		{"<?php\nuse Runtime\\Go;\nGo\\make(1);", `Runtime\Go\make`, ""},
	} {
		call := goCall(t, test.src)
		if call.Name != test.name || call.Fallback != test.fallback {
			t.Errorf("%q = %s / %s, want %s / %s", test.src, call.Name, call.Fallback, test.name, test.fallback)
		}
	}
}

// TestGoRuntimeFold covers the conversion of a literal. The parser applies the
// conversion; no engine sees the conversion. A literal stands where the call
// stood, under every width go has, holding the type the width names. A
// conversion php must read the value for stays a call at run time. A call over
// anything but one literal stays a call.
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
		src := "<?php\nuse Runtime\\Go;\n$x = " + test.src + ";"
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

	// A string literal that folds to itself keeps the node, plus the quoting
	// the source used.
	lit := mustParse(t, "<?php\nuse Runtime\\Go;\n$x = string('x');").Stmts[1].(*model.Assign).Value.(*model.Lit)
	if lit.Raw != "'x'" {
		t.Errorf("the folded literal reads %q, want the source spelling", lit.Raw)
	}

	for _, src := range []string{
		`int64("12")`, `int64(1.5)`, `int64($n)`, `int64()`, `int64(1, 2)`, `int64(...)`,
		`len("abc")`, `make("[]int", 1)`,
	} {
		call := goCall(t, "<?php\nuse Runtime\\Go;\n"+src+";")
		if call.Fallback == "" {
			t.Errorf("%s compiled to a call to %s, want the go binding", src, call.Name)
		}
	}
}

// TestGoRuntimeMakeType covers make's first argument, the sole place a type
// stands where php puts an expression. The binding reads the spelling with a
// class name qualified, and the formatter prints the spelling the source wrote.
func TestGoRuntimeMakeType(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, value, raw string }{
		{"<?php\nuse Runtime\\Go;\nmake([]string, 0, 10);", "[]string", "[]string"},
		{"<?php\nuse Runtime\\Go;\nmake([][]int64, 1);", "[][]int64", "[][]int64"},
		{"<?php\nuse Runtime\\Go;\nmake([]User, 1);", "[]User", "[]User"},
		{"<?php\nnamespace App;\nuse Runtime\\Go;\nfunction f() { make([]User, 1); }", `[]App\User`, "[]User"},
		{"<?php\nuse Runtime\\Go;\nmake([]\\Other\\User, 1);", `[]Other\User`, `[]Other\User`},
		// A class the file imported qualifies like any other name. The source
		// keeps the short spelling it wrote.
		{"<?php\nuse Runtime\\Go;\nuse Other\\User;\nmake([]User, 1);", `[]Other\User`, "[]User"},
		// The type is a string a script may write by hand, which is the same
		// call and takes the same path to the binding.
		{`<?php` + "\nuse Runtime\\Go;\nmake(\"[]string\", 1);", "[]string", `"[]string"`},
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

	// Length and capacity are expressions. The call takes the two as any other
	// call takes its arguments.
	call := goCall(t, "<?php\nuse Runtime\\Go;\nmake([]int, count($a), 2 * $n);")
	if len(call.Args) != 3 {
		t.Errorf("make([]int, count($a), 2 * $n) took %d arguments, want 3", len(call.Args))
	}

	for _, src := range []string{"make([], 1);", "make([]$type, 1);", "make([]int 1);"} {
		if _, err := Parse("<?php\nuse Runtime\\Go;\n" + src); err == nil {
			t.Errorf("%s parsed, want an error", src)
		}
	}
}

// TestGoRuntimeSliceHint covers the `[]T` type hint, which php has no spelling
// for and phpscript reads in a file that imported the go runtime: on a
// parameter, on a return type and on a property. No engine downstream reads a
// type; the parser keeps the spelling for the formatter to print back.
func TestGoRuntimeSliceHint(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, params, returns string }{
		{"function f([]int64 $a): []float64 {}", "[]int64", "[]float64"},
		{"function f([][]string $a): []Row {}", "[][]string", "[]Row"},
		{"function f(?[]int $a) {}", "?[]int", ""},
		{"function f([]\\Other\\Row $a) {}", `[]\Other\Row`, ""},
		// A bracket in a type position opens a type. An array literal does not
		// open there. A hint php does spell still reads as it did.
		{"function f(array $a): string {}", "array", "string"},
	} {
		fn := mustParse(t, "<?php\nuse Runtime\\Go;\n"+test.src).Stmts[1].(*model.FuncDecl)
		if fn.Params[0].Type != test.params || fn.ReturnType != test.returns {
			t.Errorf("%s = %q / %q, want %q / %q", test.src, fn.Params[0].Type, fn.ReturnType, test.params, test.returns)
		}
	}

	// A property declares one as well. The class table ends a type hint: the
	// runtime reads none of them.
	class := mustParse(t, "<?php\nuse Runtime\\Go;\nclass Totals { public []int64 $counts; }").Stmts[1].(*model.ClassDecl)
	if class.Fields[0].Type != "[]int64" {
		t.Errorf("the property reads %q, want []int64", class.Fields[0].Type)
	}

	// The syntax comes with the import, as the bare names do: a file that
	// imported none of it reads php's grammar, which has no slice type.
	if _, err := Parse("<?php\nfunction f([]int $a) {}"); err == nil {
		t.Error("a slice hint parsed in a file that imported nothing")
	}
}

// TestGoRuntimeSelectorHint covers the `pkg.Type` hint a file that imported
// the go runtime writes on a parameter or a return type.
func TestGoRuntimeSelectorHint(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ src, params, returns string }{
		{"function f(http.Request $r): http.ResponseWriter {}", "http.Request", "http.ResponseWriter"},
		{"function f([]http.Request $rs): []http.Cookie {}", "[]http.Request", "[]http.Cookie"},
		{"function f(*http.Request $r): *http.Cookie {}", "*http.Request", "*http.Cookie"},
		{"function f([]*http.Request $rs) {}", "[]*http.Request", ""},
	} {
		fn := mustParse(t, "<?php\nuse Runtime\\Go;\n"+test.src).Stmts[1].(*model.FuncDecl)
		if fn.Params[0].Type != test.params || fn.ReturnType != test.returns {
			t.Errorf("%s = %q / %q, want %q / %q", test.src, fn.Params[0].Type, fn.ReturnType, test.params, test.returns)
		}
	}

	if _, err := Parse("<?php\nfunction f(http.Request $r) {}"); err == nil {
		t.Error("a dotted hint parsed in a file that imported nothing")
	}
	if _, err := Parse("<?php\nfunction f(*http.Request $r) {}"); err == nil {
		t.Error("a pointer hint parsed in a file that imported nothing")
	}
}

// goLitExpr parses `$x = <literal>` with the import and answers the literal.
func goLitExpr(t *testing.T, src string) model.Expr {
	t.Helper()
	prog := mustParse(t, "<?php\nuse Runtime\\Go;\n$x = "+src+";")
	switch last := prog.Stmts[len(prog.Stmts)-1].(type) {
	case *model.Assign:
		return last.Value
	case *model.ExprStmt:
		return last.X.(*model.AssignExpr).Value
	}
	t.Fatalf("the last statement is no assignment")
	return nil
}

// TestGoLiteralParsing covers the go runtime's composite literals: `[...]` a
// slice, `{...}` a map, the typed forms, and the refusal of array().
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
		if _, err := Parse("<?php\nuse Runtime\\Go;\n$a = " + src + ";"); err == nil {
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

// TestGoPointerParsing covers `&` and `*` in the go runtime: `&$a` is an
// address; `*$p` is a dereference. The target of `*$p = 2` is an lvalue.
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
		value := mustParse(t, "<?php\nuse Runtime\\Go;\n"+test.src).Stmts[1].(*model.Assign).Value
		if !test.want(value) {
			t.Errorf("%s = %T", test.src, value)
		}
	}

	target := mustParse(t, "<?php\nuse Runtime\\Go;\n*$p = 2;").Stmts[1].(*model.Assign).Target
	if _, ok := target.(*model.Deref); !ok {
		t.Errorf("*$p = 2 assigns through a %T", target)
	}

	// go takes the address of storage alone: a call answers no address.
	if _, err := Parse("<?php\nuse Runtime\\Go;\n$p = &f();"); err == nil {
		t.Error("&f() parsed, want an error")
	}

	// The operators arrive with the go runtime: a php file keeps `&` as the
	// reference marker and `*` as multiplication.
	ref := mustParse(t, "<?php\n$p = &$a;").Stmts[0].(*model.Assign).Value
	if _, ok := ref.(*model.Ref); !ok {
		t.Errorf("a php file read `&$a` as a %T, want a Ref", ref)
	}
	bin := mustParse(t, "<?php\n$v = 2 * $p;").Stmts[0].(*model.Assign).Value
	if b, ok := bin.(*model.Binary); !ok || b.Op != "*" {
		t.Errorf("a php file read `2 * $p` as a %T, want a product", bin)
	}
}

// TestGoRuntimeImportSpellings covers three ways a file can name the namespace
// in a `use`. The parser reads each for the binding; the runtime reads each
// for the install.
func TestGoRuntimeImportSpellings(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		src  string
		want bool
	}{
		{"<?php\nuse Runtime\\Go;\n", true},
		{"<?php\nuse Runtime\\Go\\make;\n", false},
		{"<?php\nuse function Runtime\\Go\\make;\n", false},
		{"<?php\nuse Runtime\\Gone;\n", false},
	} {
		p := &parser{}
		p.useGo(importPath(t, test.src))
		if p.goRuntime != test.want {
			t.Errorf("%q binds go's builtins: %v, want %v", test.src, p.goRuntime, test.want)
		}
	}
}

// importPath returns the path the first import of src names.
func importPath(t *testing.T, src string) string {
	t.Helper()
	prog := mustParse(t, src)
	use, ok := prog.Stmts[0].(*model.Use)
	if !ok || len(use.Imports) == 0 {
		t.Fatalf("%s: the first statement imports nothing", src)
	}
	return use.Imports[0].Path
}

// TestParseFileOptionsGoRuntime covers a file that writes no use statement.
func TestParseFileOptionsGoRuntime(t *testing.T) {
	prog, err := ParseFileOptions("x.php", `<?php import "strings"; echo strings.ToUpper("go");`, Options{GoRuntime: true})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	use, ok := prog.Stmts[0].(*model.Use)
	if !ok || len(use.Imports) != 1 || use.Imports[0].Package != "strings" {
		t.Fatalf("no import statement in the parse tree: %#v", prog.Stmts)
	}

	prog, err = ParseFileOptions("x.php", `<?php import "strings";`, Options{})
	if err != nil {
		t.Fatalf("parse without the mode: %v", err)
	}
	if _, ok := prog.Stmts[0].(*model.Use); ok {
		t.Fatal("import parsed as a use statement without the mode")
	}
}

// TestParseGoCatch covers the two runtime clauses and the name refused.
func TestParseGoCatch(t *testing.T) {
	for _, src := range []string{
		`<?php try { throw "x"; } catch (error $e) { echo $e; }`,
		`<?php try { throw "x"; } catch (\error $e) { echo $e; }`,
		`<?php try { throw "x"; } catch ($e) { echo $e; }`,
	} {
		if _, err := ParseFileOptions("x.php", src, Options{GoRuntime: true}); err != nil {
			t.Errorf("parse %q: %v", src, err)
		}
	}
	if _, err := ParseFileOptions("x.php", `<?php try {} catch (Exception $e) {}`, Options{GoRuntime: true}); err == nil {
		t.Error("the go runtime parsed a catch clause naming Exception")
	}
	// A php runtime keeps the class clause, with or without the import.
	for _, src := range []string{
		`<?php try {} catch (Exception $e) {}`,
		`<?php use Runtime\Go; try {} catch (Exception $e) {}`,
	} {
		if _, err := ParseFileOptions("x.php", src, Options{}); err != nil {
			t.Errorf("php runtime parse %q: %v", src, err)
		}
	}
}

// TestParseGoSyntaxKeepsPHPCatch covers the parse mode the go area selects: go's syntax, php's catch clause.
func TestParseGoSyntaxKeepsPHPCatch(t *testing.T) {
	src := "<?php\n\ntry {\n\tpanic(\"boom\");\n} catch (RuntimeException $e) {\n}\n"
	if _, err := ParseFileOptions("x.php", src, Options{GoSyntax: true}); err != nil {
		t.Errorf("go syntax refused a php catch clause: %v", err)
	}
	if _, err := ParseFileOptions("x.php", src, Options{GoRuntime: true}); err == nil {
		t.Error("the go runtime parsed a php catch clause")
	}
}

// TestParseGoStrictEquality covers the comparison operators the runtime refuses.
func TestParseGoStrictEquality(t *testing.T) {
	for _, op := range []string{"===", "!=="} {
		src := `<?php $a = 1 == 1;`
		src = strings.ReplaceAll(src, "==", op)
		if _, err := ParseFileOptions("x.php", src, Options{GoRuntime: true}); err == nil {
			t.Errorf("the go runtime parsed %s", op)
		}
		if _, err := ParseFileOptions("x.php", src, Options{}); err != nil {
			t.Errorf("the php runtime refused %s: %v", op, err)
		}
	}
}
