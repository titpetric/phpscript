package runner_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// items wraps the values of one composite literal as entries.
func items(vals ...any) []model.ArrayItem {
	out := make([]model.ArrayItem, len(vals))
	for i, v := range vals {
		out[i] = model.ArrayItem{Val: lit(v)}
	}
	return out
}

// TestGoLit covers the go runtime's composite literals: []any and
// map[string]any by inference, the typed slice and map by spelling, and the
// nested forms that convert each entry.
func TestGoLit(t *testing.T) {
	t.Parallel()
	r := mustNew(t, nil, rt.Options{})
	scope := rt.NewScope()

	eval := func(t *testing.T, e model.Expr) any {
		t.Helper()
		got, err := r.Eval(e, scope)
		if err != nil {
			t.Fatalf("Eval: %v", err)
		}
		return got
	}

	t.Run("composite", func(t *testing.T) {
		list := eval(t, &model.GoLit{Items: items(int64(1), int64(2), int64(3))})
		if got, ok := list.([]any); !ok || len(got) != 3 || got[2] != int64(3) {
			t.Errorf("[] literal = %#v, want []any{1, 2, 3}", list)
		}

		byName := eval(t, &model.GoLit{Map: true, Items: []model.ArrayItem{
			{Key: lit("a"), Val: lit(int64(1))},
			{Key: lit("b"), Val: lit(int64(2))},
		}})
		if got, ok := byName.(map[string]any); !ok || got["b"] != int64(2) {
			t.Errorf("{} literal = %#v, want map[string]any", byName)
		}

		names := eval(t, &model.GoLit{ValType: "[]string", Items: items("ada", "grace")})
		if got, ok := names.([]string); !ok || got[1] != "grace" {
			t.Errorf("[]string literal = %#v, want []string", names)
		}

		ages := eval(t, &model.GoLit{Map: true, KeyType: "string", ValType: "int", Items: []model.ArrayItem{
			{Key: lit("ada"), Val: lit(int64(36))},
		}})
		if got, ok := ages.(map[string]int64); !ok || got["ada"] != 36 {
			t.Errorf("map[string]int literal = %#v, want map[string]int64", ages)
		}

		eval(t, &model.GoLit{ValType: "[]int8", Items: items(int64(300))})
	})

	t.Run("infer", func(t *testing.T) {
		nums := eval(t, &model.GoLit{ValType: "[]", Items: items(int64(1), int64(2))})
		if got, ok := nums.([]int64); !ok || got[1] != 2 {
			t.Errorf("[]{1, 2} = %#v, want []int64", nums)
		}

		grid := eval(t, &model.GoLit{ValType: "[][]", Items: items([]string{"a", "b"}, []string{"c"})})
		if got, ok := grid.([][]string); !ok || got[1][0] != "c" {
			t.Errorf("[][] literal = %#v, want [][]string", grid)
		}

		mixed := eval(t, &model.GoLit{ValType: "[]", Items: items(int64(1), 2.5)})
		if got, ok := mixed.([]float64); !ok || got[1] != 2.5 {
			t.Errorf("mixed number list = %#v, want []float64", mixed)
		}
	})

	t.Run("nested", func(t *testing.T) {
		rows := eval(t, &model.GoLit{ValType: "[][]string", Items: items([]any{"a", "b"}, []any{"c"})})
		if got, ok := rows.([][]string); !ok || len(got) != 2 || got[0][1] != "b" || got[1][0] != "c" {
			t.Errorf("[][]string literal = %#v, want [[a b] [c]]", rows)
		}

		byName := eval(t, &model.GoLit{Map: true, KeyType: "string", ValType: "[]int", Items: []model.ArrayItem{
			{Key: lit("evens"), Val: lit([]any{int64(2), int64(4)})},
		}})
		evens, ok := byName.(map[string][]int64)
		if !ok || len(evens["evens"]) != 2 || evens["evens"][1] != 4 {
			t.Errorf("map[string][]int literal = %#v, want evens [2 4]", byName)
		}

		users := eval(t, &model.GoLit{ValType: "[]map[string]int", Items: items(map[string]any{"ada": int64(36)})})
		list, ok := users.([]map[string]int64)
		if !ok || len(list) != 1 || list[0]["ada"] != 36 {
			t.Errorf("[]map[string]int literal = %#v, want one map", users)
		}
	})
}
