package model_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
)

func TestNode(t *testing.T) {
	t.Parallel()
	statements := map[string]model.Node{
		"Foreach":   &model.Foreach{},
		"DoWhile":   &model.DoWhile{},
		"Use":       &model.Use{},
		"Declare":   &model.Declare{},
		"Unset":     &model.Unset{},
		"StaticVar": &model.StaticVar{},
		"Global":    &model.Global{},
		"ConstDecl": &model.ConstDecl{},
		"Throw":     &model.Throw{},
		"Try":       &model.Try{},
		"Break":     &model.Break{},
		"Continue":  &model.Continue{},
	}
	for name, node := range statements {
		if _, ok := node.(model.Stmt); !ok {
			t.Errorf("%s is no Stmt, so no statement list holds it", name)
		}
		if _, ok := node.(model.Expr); ok {
			t.Errorf("%s is an Expr as well, which of the statements only Include is", name)
		}
	}

	expressions := map[string]model.Node{
		"Ref":        &model.Ref{},
		"ClassConst": &model.ClassConst{},
		"StaticProp": &model.StaticProp{},
		"Cast":       &model.Cast{},
		"AssignExpr": &model.AssignExpr{},
		"ListExpr":   &model.ListExpr{},
		"GoLit":      &model.GoLit{},
		"AddrOf":     &model.AddrOf{},
		"Deref":      &model.Deref{},
	}
	for name, node := range expressions {
		if _, ok := node.(model.Expr); !ok {
			t.Errorf("%s is no Expr, so nothing evaluates it", name)
		}
		if _, ok := node.(model.Stmt); ok {
			t.Errorf("%s is a Stmt as well, which of the expressions only Include is", name)
		}
	}

	var include model.Node = &model.Include{Keyword: "require_once", Once: true}
	if _, ok := include.(model.Stmt); !ok {
		t.Error("Include is no Stmt, so a statement list cannot hold it")
	}
	if _, ok := include.(model.Expr); !ok {
		t.Error("Include is no Expr, so `$x = include 'f.php'` has no node")
	}
}

func TestSourceSpan(t *testing.T) {
	t.Parallel()
	first := &model.Break{Line: 4}
	middle := &model.Continue{Line: 6}
	last := &model.Break{Line: 9}

	prog := &model.Program{
		Stmts: []model.Stmt{first, middle, last},
		SourceSpans: map[model.Stmt]model.SourceSpan{
			first:  {Start: 4, End: 4},
			middle: {Start: 6, End: 6},
			last:   {Start: 9, End: 9},
		},
	}
	if got := len(prog.SourceSpans); got != 3 {
		t.Fatalf("the span map holds %d entries, want 3: two nodes shared an address", got)
	}
	for _, stmt := range prog.Stmts {
		span, ok := prog.SourceSpans[stmt]
		if !ok {
			t.Fatalf("%T carries no span", stmt)
		}
		if span.Start != span.End {
			t.Errorf("%T spans %d to %d, want one line", stmt, span.Start, span.End)
		}
	}

	same := map[model.Stmt]model.SourceSpan{}
	same[&model.Break{Line: 4}] = model.SourceSpan{Start: 4, End: 4}
	same[&model.Break{Line: 4}] = model.SourceSpan{Start: 7, End: 7}
	if got := len(same); got != 2 {
		t.Errorf("two Break nodes written on one line share %d map key, want 2 keys", got)
	}

	span := model.SourceSpan{Start: 10, End: 12}
	if got := span.End - span.Start + 1; got != 3 {
		t.Errorf("the span 10 to 12 covers %d lines, want 3", got)
	}
}

func TestArrayItem(t *testing.T) {
	t.Parallel()
	appended := model.ArrayItem{Val: &model.Lit{Value: "v"}}
	keyedNull := model.ArrayItem{Key: &model.Lit{Value: nil}, Val: &model.Lit{Value: "v"}}

	if appended.Key != nil {
		t.Error("a list-style entry carries a key expression")
	}
	if keyedNull.Key == nil {
		t.Fatal("`[null => v]` lost its key expression")
	}
	if got := keyedNull.Key.(*model.Lit).Value; got != nil {
		t.Errorf("the key literal holds %v, want nil", got)
	}

	lit := &model.ArrayLit{Items: []model.ArrayItem{appended, keyedNull}}
	var keys []model.Expr
	for _, item := range lit.Items {
		if item.Val == nil {
			t.Error("an entry carries no value")
		}
		keys = append(keys, item.Key)
	}
	if want := []model.Expr{nil, keyedNull.Key}; !reflect.DeepEqual(keys, want) {
		t.Errorf("the literal's keys are %v, want %v", keys, want)
	}
}

func TestUse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		stmt  *model.Use
		kind  string
		alias string
	}{
		{"class", &model.Use{Imports: []model.UseImport{{Path: `A\B\C`}}}, "", ""},
		{"aliased class", &model.Use{Imports: []model.UseImport{{Path: `A\B\C`, Alias: "D"}}}, "", "D"},
		{"function", &model.Use{Kind: "function", Imports: []model.UseImport{{Path: `A\f`}}}, "function", ""},
		{"const", &model.Use{Kind: "const", Imports: []model.UseImport{{Path: `A\K`}}}, "const", ""},
	} {
		if got := tc.stmt.Kind; got != tc.kind {
			t.Errorf("%s: Kind = %q, want %q", tc.name, got, tc.kind)
		}
		if got := tc.stmt.Imports[0].Alias; got != tc.alias {
			t.Errorf("%s: Alias = %q, want %q", tc.name, got, tc.alias)
		}
		if got := tc.stmt.Imports[0].Path; got == "" {
			t.Errorf("%s: the import carries no path", tc.name)
		}
	}

	grouped := &model.Use{Imports: []model.UseImport{{Path: "A"}, {Path: "B", Alias: "C"}}}
	if got := len(grouped.Imports); got != 2 {
		t.Errorf("`use A, B as C;` holds %d imports, want 2", got)
	}
}

func TestDeclare(t *testing.T) {
	t.Parallel()
	strict := &model.Declare{Directives: []model.DeclareDirective{
		{Name: "strict_types", Value: &model.Lit{Value: int64(1)}},
	}}
	if strict.Block {
		t.Error("`declare(strict_types=1);` is marked as the block spelling")
	}
	if got := len(strict.Directives); got != 1 {
		t.Fatalf("the statement holds %d directives, want 1", got)
	}
	if got := strict.Directives[0].Name; got != "strict_types" {
		t.Errorf("the directive is named %q, want \"strict_types\"", got)
	}
	if strict.Directives[0].Value == nil {
		t.Error("the directive carries no value")
	}

	empty := &model.Declare{
		Directives: []model.DeclareDirective{{Name: "ticks", Value: &model.Lit{Value: int64(1)}}},
		Block:      true,
	}
	if !empty.Block {
		t.Error("an empty `declare(ticks=1) {}` lost the block spelling")
	}
	if got := len(empty.Body); got != 0 {
		t.Errorf("the block holds %d statements, want 0", got)
	}

	pair := &model.Declare{Directives: []model.DeclareDirective{
		{Name: "ticks", Value: &model.Lit{Value: int64(1)}},
		{Name: "strict_types", Value: &model.Lit{Value: int64(1)}},
	}}
	if got := len(pair.Directives); got != 2 {
		t.Errorf("`declare(ticks=1, strict_types=1)` holds %d directives, want 2", got)
	}
}

func TestStaticVar(t *testing.T) {
	t.Parallel()
	decl := &model.StaticVar{Vars: []model.StaticVarDecl{
		{Name: "count", Default: &model.Lit{Value: int64(0)}},
		{Name: "seen"},
		{Name: "cache", Default: &model.Lit{Value: nil}},
	}}

	if got := len(decl.Vars); got != 3 {
		t.Fatalf("the declaration holds %d entries, want 3", got)
	}
	for _, entry := range decl.Vars {
		if entry.Name == "" {
			t.Error("an entry carries no name")
		}
		if strings.HasPrefix(entry.Name, "$") {
			t.Errorf("the name %q kept its sigil", entry.Name)
		}
	}
	if decl.Vars[1].Default != nil {
		t.Error("`static $seen;` carries an initializer")
	}
	if decl.Vars[2].Default == nil {
		t.Fatal("`static $cache = null;` lost its initializer")
	}
	if got := decl.Vars[2].Default.(*model.Lit).Value; got != nil {
		t.Errorf("the initializer holds %v, want nil", got)
	}
}

func TestCatch(t *testing.T) {
	t.Parallel()
	try := &model.Try{
		Body: []model.Stmt{&model.Throw{X: &model.New{Class: "RuntimeException"}}},
		Catches: []model.Catch{
			{Type: "TypeError", Var: "e", Line: 4},
			{Type: "RuntimeException|LogicException", Var: "err", Line: 6},
		},
		Finally:     []model.Stmt{&model.Echo{Args: []model.Expr{&model.Lit{Value: "done"}}}},
		FinallyLine: 8,
	}

	if got := len(try.Catches); got != 2 {
		t.Fatalf("the statement holds %d catch clauses, want 2", got)
	}
	for i, clause := range try.Catches {
		if clause.Type == "" {
			t.Errorf("clause %d declares no type, which PHP rejects", i)
		}
		if clause.Var == "" {
			t.Errorf("clause %d binds no variable", i)
		}
		if strings.HasPrefix(clause.Var, "$") {
			t.Errorf("clause %d kept the sigil on %q", i, clause.Var)
		}
		if clause.Line == 0 {
			t.Errorf("clause %d records no source line, so a comment above it has nowhere to go", i)
		}
	}
	if try.Catches[0].Line >= try.Catches[1].Line {
		t.Error("the clauses are not in source order")
	}
	if got, want := strings.Split(try.Catches[1].Type, "|"), []string{"RuntimeException", "LogicException"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the union filter names %v, want %v", got, want)
	}
	if try.FinallyLine <= try.Catches[1].Line {
		t.Error("the finally keyword is recorded above the last catch clause")
	}
}

func TestSwitchCase(t *testing.T) {
	t.Parallel()
	sw := &model.Switch{
		Cond: &model.Var{Name: "code"},
		Cases: []model.SwitchCase{
			{Value: &model.Lit{Value: int64(200)}, Line: 3},
			{Value: &model.Lit{Value: int64(201)}, Line: 4, Body: []model.Stmt{
				&model.Echo{Args: []model.Expr{&model.Lit{Value: "ok"}}},
				&model.Break{Line: 6},
			}},
		},
		Default: []model.Stmt{&model.Echo{Args: []model.Expr{&model.Lit{Value: "other"}}}},
	}

	if got := len(sw.Cases); got != 2 {
		t.Fatalf("the switch holds %d arms, want 2", got)
	}
	if got := len(sw.Cases[0].Body); got != 0 {
		t.Errorf("the falling-through arm holds %d statements, want 0", got)
	}
	if got := len(sw.Cases[1].Body); got != 2 {
		t.Errorf("the breaking arm holds %d statements, want 2", got)
	}
	for i, arm := range sw.Cases {
		if arm.Value == nil {
			t.Errorf("arm %d carries no value, which of the arms only default does", i)
		}
		if arm.Line == 0 {
			t.Errorf("arm %d records no source line", i)
		}
	}
	if sw.Cases[0].Line >= sw.Cases[1].Line {
		t.Error("the arms are not in source order")
	}
	if got := len(sw.Default); got != 1 {
		t.Errorf("the default arm holds %d statements, want 1", got)
	}
}

func TestClosureUse(t *testing.T) {
	t.Parallel()
	total := &model.Var{Name: "total"}
	fn := &model.Closure{
		Params: []model.Param{{Name: "item"}},
		Uses:   []model.ClosureUse{{Name: "total", ByRef: true}, {Name: "sep"}},
		Body: []model.Stmt{
			&model.Assign{Target: total, Op: "+=", Value: &model.Var{Name: "item"}},
		},
	}

	if got := len(fn.Uses); got != 2 {
		t.Fatalf("the capture list holds %d names, want 2", got)
	}
	if !fn.Uses[0].ByRef {
		t.Error("`&$total` lost its reference marker")
	}
	if fn.Uses[1].ByRef {
		t.Error("`$sep` was recorded as a reference capture")
	}
	for _, use := range fn.Uses {
		if strings.HasPrefix(use.Name, "$") {
			t.Errorf("the captured name %q kept its sigil", use.Name)
		}
	}
}
