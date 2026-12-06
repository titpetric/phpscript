package runner_test

import (
	"math"
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// keyed is a model.Keyed holding named entries, for the index reads that go
// through the keyed branch.
type keyed struct{ vals map[string]any }

func (k keyed) Len() int                         { return len(k.vals) }
func (k keyed) Range(fn func(key, val any) bool) { fn(k.vals, nil) }
func (k keyed) Read(name string) any             { return k.vals[name] }
func (k keyed) Has(name string) bool             { _, ok := k.vals[name]; return ok }
func (k keyed) Write(name string, val any)       { k.vals[name] = val }
func (k keyed) Delete(name string)               { delete(k.vals, name) }

// TestConvert covers the PHP coercions one expression at a time: string
// rendering, truthiness, numeric parsing, casts, object conversion, and the
// key normalisation an index read applies.
func TestConvert(t *testing.T) {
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

	t.Run("string", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			value any
			want  string
		}{
			{"a string", "text", "text"},
			{"an int64", int64(-42), "-42"},
			{"an error", &rt.TypeError{Name: "f", Position: 1, Want: "int", Got: "string"}, "f(): Argument #1 must be of type int, string given"},
			{"true", true, "1"},
			{"false", false, ""},
			{"null", nil, ""},
		} {
			expr := &model.Binary{Op: ".", Left: lit(tc.value), Right: lit("")}
			if got := eval(t, expr); got != tc.want {
				t.Errorf("%s: string form = %q, want %q", tc.name, got, tc.want)
			}
		}
	})

	t.Run("truthy", func(t *testing.T) {
		filled := model.NewArray()
		filled.Append(int64(1))

		for _, tc := range []struct {
			name  string
			value any
			want  bool
		}{
			{"null", nil, false},
			{"false", false, false},
			{"true", true, true},
			{"an empty string", "", false},
			{"the string zero", "0", false},
			{"the string zero point zero", "0.0", true},
			{"a non-empty string", "no", true},
			{"zero", int64(0), false},
			{"a non-zero int", int64(-1), true},
			{"zero as a float", 0.0, false},
			{"an empty array", model.NewArray(), false},
			{"a filled array", filled, true},
			{"empty bytes", []byte(""), false},
			{"the bytes zero", []byte("0"), false},
			{"an empty slice", []string{}, false},
			{"a filled slice", []string{"a"}, true},
		} {
			expr := &model.Ternary{Cond: lit(tc.value), Then: lit(int64(1)), Else: lit(int64(0))}
			got, err := r.Eval(expr, scope)
			if err != nil {
				t.Errorf("%s: Eval: %v", tc.name, err)
				continue
			}
			if got != int64(1) && got != int64(0) {
				t.Errorf("%s: ternary = %#v, want 0 or 1", tc.name, got)
				continue
			}
			if (got == int64(1)) != tc.want {
				t.Errorf("%s: truthiness = %v, want %v", tc.name, got == int64(1), tc.want)
			}
		}
	})

	t.Run("toInt", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			value any
			want  int64
		}{
			{"an int", 7, 7},
			{"an int64", int64(-7), -7},
			{"a float", -7.9, -7},
			{"true", true, 1},
			{"false", false, 0},
			{"a numeric string", "12abc", 12},
			{"a float string", "  -7.9z", -7},
			{"a non-numeric string", "abc", 0},
			{"over int64", "99999999999999999999", math.MaxInt64},
			{"under int64", "-99999999999999999999", math.MinInt64},
			{"a named Go scalar", rt.Size(4096), 4096},
			{"null", nil, 0},
		} {
			expr := &model.Cast{Type: "int", X: lit(tc.value)}
			if got := eval(t, expr); got != tc.want {
				t.Errorf("%s: (int) = %#v, want %d", tc.name, got, tc.want)
			}
		}
	})

	t.Run("toFloat", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			value any
			want  float64
		}{
			{"an int", 3, 3},
			{"an int64", int64(3), 3},
			{"a float", 2.5, 2.5},
			{"true", true, 1},
			{"a numeric string", "2.5kg", 2.5},
			{"a non-numeric string", "kg", 0},
			{"null", nil, 0},
		} {
			expr := &model.Cast{Type: "float", X: lit(tc.value)}
			if got := eval(t, expr); got != tc.want {
				t.Errorf("%s: (float) = %#v, want %v", tc.name, got, tc.want)
			}
		}
	})

	t.Run("cast", func(t *testing.T) {
		filled := model.NewArray()
		filled.Append(int64(9))

		for _, tc := range []struct {
			typ   string
			value any
			want  any
		}{
			{"bool", "0", false},
			{"boolean", "1", true},
			{"int", "12abc", int64(12)},
			{"integer", filled, int64(1)},
			{"int", model.NewArray(), int64(0)},
			{"float", "2.5kg", 2.5},
			{"double", int64(3), 3.0},
			{"string", int64(42), "42"},
			{"string", true, "1"},
			{"unknown", "as is", "as is"},
		} {
			expr := &model.Cast{Type: tc.typ, X: lit(tc.value)}
			if got := eval(t, expr); got != tc.want {
				t.Errorf("(%s)%#v = %#v, want %#v", tc.typ, tc.value, got, tc.want)
			}
		}
	})

	t.Run("cast array", func(t *testing.T) {
		if got := eval(t, &model.Cast{Type: "array", X: lit(nil)}).(*model.Array); got.Len() != 0 {
			t.Errorf("(array) null has %d entries, want 0", got.Len())
		}

		wrapped := eval(t, &model.Cast{Type: "array", X: lit("text")}).(*model.Array)
		if value, _ := wrapped.Get(int64(0)); value != "text" {
			t.Errorf("(array) on a scalar holds %#v at key 0, want the scalar", value)
		}

		obj := model.NewObject(&model.Class{Name: "Row", Fields: []model.Field{{Name: "id"}, {Name: "name"}}})
		obj.SetProp("name", "ada")
		obj.SetProp("id", int64(7))
		out := eval(t, &model.Cast{Type: "array", X: lit(obj)}).(*model.Array)
		if got, want := out.Keys(), []any{"id", "name"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("(array) on an object reads keys %v, want %v", got, want)
		}

		converted := eval(t, &model.Cast{Type: "array", X: lit([]string{"a", "b"})}).(*model.Array)
		if converted.Len() != 2 {
			t.Errorf("(array) on a slice has %d entries, want 2", converted.Len())
		}
	})

	t.Run("to object", func(t *testing.T) {
		empty := eval(t, &model.Cast{Type: "object", X: lit(nil)}).(*model.Object)
		if empty.Len() != 0 {
			t.Errorf("(object) null has %d properties, want 0", empty.Len())
		}

		arr := model.NewArray()
		arr.Set("name", "ada")
		converted := eval(t, &model.Cast{Type: "object", X: lit(arr)}).(*model.Object)
		if value, ok := converted.Prop("name"); !ok || value != "ada" {
			t.Errorf("(object) on an array holds %#v under name", value)
		}

		scalar := eval(t, &model.Cast{Type: "object", X: lit(int64(5))}).(*model.Object)
		if value, ok := scalar.Prop("scalar"); !ok || value != int64(5) {
			t.Errorf("(object) on a scalar holds %#v under scalar", value)
		}

		obj := model.NewObject(&model.Class{Name: "Store"})
		if got := eval(t, &model.Cast{Type: "object", X: lit(obj)}); got != any(obj) {
			t.Error("(object) on an object did not answer the same instance")
		}
	})

	t.Run("key string", func(t *testing.T) {
		subject := keyed{vals: map[string]any{"3": "three", "1": "one", "name": "named"}}
		for _, tc := range []struct {
			key  any
			want any
		}{
			{int64(3), "three"},
			{"name", "named"},
			{"3", "three"},
			{true, "one"},
		} {
			expr := &model.Index{Base: lit(subject), Index: lit(tc.key)}
			if got := eval(t, expr); got != tc.want {
				t.Errorf("keyed index %#v = %q, want %q", tc.key, got, tc.want)
			}
		}
	})

	t.Run("normalize key", func(t *testing.T) {
		arr := model.NewArray()
		arr.Set(int64(3), "three")
		arr.Set(int64(1), "one")
		arr.Set("name", "named")
		arr.Set("", "empty")

		for _, tc := range []struct {
			key  any
			want any
		}{
			{"3", "three"},
			{int64(3), "three"},
			{3, "three"},
			{"name", "named"},
			{true, "one"},
			{nil, "empty"},
		} {
			expr := &model.Index{Base: lit(arr), Index: lit(tc.key)}
			if got := eval(t, expr); got != tc.want {
				t.Errorf("array index %#v = %q, want %q", tc.key, got, tc.want)
			}
		}
	})
}
