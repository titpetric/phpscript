package runner_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/runner/expr"
)

// TestExprCache covers the read side of the per-node cache and the
// write-through compile a caller gates a flatstack run on. The key is node
// identity, not structural equality; a refused program reports the refusal
// every call, since the cache stores no verdict.
func TestExprCache(t *testing.T) {
	t.Parallel()

	t.Run("get expr", func(t *testing.T) {
		cache := rt.NewExprCache()
		node := &model.Binary{Op: "+", Left: &model.Var{Name: "a"}, Right: &model.Lit{Value: int64(1)}}

		if _, ok := cache.GetExpr(node); ok {
			t.Fatal("GetExpr on an empty cache answered a hit")
		}

		compiled, err := expr.CompileExpr(node, &expr.Helpers{})
		if err != nil {
			t.Fatal(err)
		}
		cache.SetExpr(node, compiled)

		got, ok := cache.GetExpr(node)
		if !ok {
			t.Fatal("GetExpr missed the node it was just given")
		}
		if got != compiled {
			t.Error("GetExpr answered a program other than the one stored")
		}

		twin := &model.Binary{Op: "+", Left: &model.Var{Name: "a"}, Right: &model.Lit{Value: int64(1)}}
		if _, ok := cache.GetExpr(twin); ok {
			t.Error("GetExpr matched an equal node, want identity")
		}

		var absent *rt.ExprCache
		if _, ok := absent.GetExpr(node); ok {
			t.Error("GetExpr on a nil cache answered a hit")
		}
	})

	t.Run("ensure flat", func(t *testing.T) {
		cache := rt.NewExprCache()
		accepted := &model.Program{Stmts: []model.Stmt{&model.Echo{Args: []model.Expr{&model.Lit{Value: "ok"}}}}}

		if err := cache.EnsureFlat(accepted); err != nil {
			t.Fatalf("EnsureFlat: %v", err)
		}
		if err := cache.EnsureFlat(accepted); err != nil {
			t.Fatalf("second EnsureFlat: %v", err)
		}

		// A break outside a loop is a form the compiler refuses, which is the
		// verdict flatstack.Supports reports as "run this on the interpreter".
		refused := &model.Program{Stmts: []model.Stmt{&model.Break{Line: 1}}}
		if first := cache.EnsureFlat(refused); first == nil {
			t.Fatal("EnsureFlat accepted a break outside a loop")
		}
		if second := cache.EnsureFlat(refused); second == nil {
			t.Error("a refused program was accepted on the second call")
		}
	})
}

// The benchmarks below pin the cost of the expression engine: compilation
// and Eval per node shape. They are the before/after evidence for any engine
// change; docs/allocation-performance.md describes how to take a run and
// holds the measured history, including the expr-lang engine these
// replaced.

// benchExprRuntime builds a runtime with a small function table: names that
// collide with common builtins plus a plain binding.
func benchExprRuntime(t testing.TB) *rt.Runtime {
	r := mustNew(t, io.Discard, rt.Options{})
	for _, name := range []string{"count", "filter", "map", "len", "sum", "implode"} {
		r.RegisterFunc(name, func(args ...any) any { return nil })
	}
	r.RegisterFunc("strlen", func(args ...any) any {
		s, _ := args[0].(string)
		return int64(len(s))
	})
	return r
}

func benchNestedExpr() model.Expr {
	v := func(name string) model.Expr { return &model.Var{Name: name} }
	lit := func(val any) model.Expr { return &model.Lit{Value: val} }
	return &model.Ternary{
		Cond: &model.Binary{
			Op:    "===",
			Left:  &model.Binary{Op: "*", Left: &model.Binary{Op: "+", Left: v("a"), Right: v("b")}, Right: lit(2)},
			Right: v("c"),
		},
		Then: &model.Binary{Op: "+", Left: v("a"), Right: lit(1)},
		Else: &model.Call{Name: "strlen", Args: []model.Expr{&model.Binary{Op: ".", Left: v("s"), Right: lit("!")}}},
	}
}

// BenchmarkExprCompileDirect measures compiling a compound expression: one
// AST walk building the closure chain.
func BenchmarkExprCompileDirect(b *testing.B) {
	e := benchNestedExpr()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := expr.CompileExpr(e, &expr.Helpers{}); err != nil {
			b.Fatal(err)
		}
	}
}

// benchEval evaluates e once to fill every cache layer, then measures the
// steady state: the acquireEnv call, slot binding, and the closure run.
func benchEval(b *testing.B, e model.Expr) {
	b.Helper()
	r := benchExprRuntime(b)
	scope := rt.NewScope()
	scope.Set("a", int64(2))
	scope.Set("b", int64(3))
	scope.Set("c", int64(10))
	scope.Set("s", "hello")
	arr := model.NewArray()
	arr.Set("k", int64(42))
	scope.Set("arr", arr)

	if _, err := r.Eval(e, scope); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := r.Eval(e, scope); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEvalVar(b *testing.B) {
	benchEval(b, &model.Var{Name: "a"})
}

func BenchmarkEvalArith(b *testing.B) {
	benchEval(b, &model.Binary{Op: "+", Left: &model.Var{Name: "a"}, Right: &model.Var{Name: "b"}})
}

func BenchmarkEvalCompare(b *testing.B) {
	benchEval(b, &model.Binary{Op: "===", Left: &model.Var{Name: "a"}, Right: &model.Lit{Value: 1}})
}

func BenchmarkEvalTernary(b *testing.B) {
	benchEval(b, &model.Ternary{
		Cond: &model.Var{Name: "a"},
		Then: &model.Lit{Value: 1},
		Else: &model.Var{Name: "b"},
	})
}

func BenchmarkEvalIndex(b *testing.B) {
	benchEval(b, &model.Index{Base: &model.Var{Name: "arr"}, Index: &model.Lit{Value: "k"}})
}

func BenchmarkEvalCallBinding(b *testing.B) {
	benchEval(b, &model.Call{Name: "strlen", Args: []model.Expr{&model.Var{Name: "s"}}})
}

func BenchmarkEvalNested(b *testing.B) {
	benchEval(b, benchNestedExpr())
}

// BenchmarkEvalInterp prices a double-quoted literal that embeds expressions.
// The parts are those "user=$s k=$arr[k]!" parses to; the number is the
// per-evaluation cost of the literal, not of the parse, which happens once.
func BenchmarkEvalInterp(b *testing.B) {
	benchEval(b, &model.Interp{Parts: []model.Expr{
		&model.Lit{Value: "user="},
		&model.Var{Name: "s"},
		&model.Lit{Value: " k="},
		&model.Index{Base: &model.Var{Name: "arr"}, Index: &model.Lit{Value: "k"}},
		&model.Lit{Value: "!"},
	}})
}
