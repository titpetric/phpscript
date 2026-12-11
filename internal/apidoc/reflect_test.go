package apidoc_test

import (
	"context"
	"reflect"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/apidoc"
	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/runner"
)

func refContext(ctx context.Context, name string) string { return name }

func refVariadic(prefix string, rest ...string) string { return prefix }

func refSetter(set func(any)) {}

func refCallable(cmp func(int, int) int) {}

func refDuplicates(first, second string) string { return first + second }

func refScalars(count int, ratio float64, flag bool) {}

func refBytes(data []byte) string { return string(data) }

func refSlice(rows []string) {}

func refMap(values map[string]int) {}

func refMixed(value any) {}

func refPointer(count *int) {}

func refError(err error) error { return err }

func refPair() (int, string) { return 0, "" }

func refErrorPair() (int, error) { return 0, nil }

func refErrorOnly() error { return nil }

func refClass() generatedTime { return generatedTime{} }

func refArray(a *model.Array) {}

func refNoArgs() {}

func reflectProbeFunctions(t *testing.T) map[string]pkg.Func {
	t.Helper()
	rt := testutil.Runtime(t, nil, runner.Options{})
	rt.RegisterConstructor("Time", newGeneratedTime)
	rt.RegisterFunc("probe_context", refContext)
	rt.RegisterFunc("probe_variadic", refVariadic)
	rt.RegisterFunc("probe_setter", refSetter)
	rt.RegisterFunc("probe_callable", refCallable)
	rt.RegisterFunc("probe_duplicates", refDuplicates)
	rt.RegisterFunc("probe_scalars", refScalars)
	rt.RegisterFunc("probe_bytes", refBytes)
	rt.RegisterFunc("probe_slice", refSlice)
	rt.RegisterFunc("probe_map", refMap)
	rt.RegisterFunc("probe_mixed", refMixed)
	rt.RegisterFunc("probe_pointer", refPointer)
	rt.RegisterFunc("probe_error", refError)
	rt.RegisterFunc("probe_pair", refPair)
	rt.RegisterFunc("probe_errpair", refErrorPair)
	rt.RegisterFunc("probe_erroronly", refErrorOnly)
	rt.RegisterFunc("probe_class", refClass)
	rt.RegisterFunc("probe_array", refArray)
	rt.RegisterFunc("probe_noargs", refNoArgs)
	funcs, _ := pkg.Reflect(rt)
	byName := map[string]pkg.Func{}
	for _, f := range funcs {
		byName[f.Name] = f
	}
	return byName
}

func TestReflectParameterShapes(t *testing.T) {
	t.Parallel()
	funcs := reflectProbeFunctions(t)
	for _, tt := range []struct {
		probe string
		want  []pkg.Param
	}{
		{probe: "probe_context", want: []pkg.Param{{Name: "string", Type: "string"}}},
		{probe: "probe_variadic", want: []pkg.Param{{Name: "string", Type: "string"}, {Name: "args", Type: "string", Variadic: true}}},
		{probe: "probe_setter", want: []pkg.Param{{Name: "ref", ByRef: true}}},
		{probe: "probe_callable", want: []pkg.Param{{Name: "callback", Type: "callable"}}},
		{probe: "probe_duplicates", want: []pkg.Param{{Name: "string1", Type: "string"}, {Name: "string2", Type: "string"}}},
		{probe: "probe_scalars", want: []pkg.Param{{Name: "num1", Type: "int"}, {Name: "num2", Type: "float"}, {Name: "flag", Type: "bool"}}},
		{probe: "probe_bytes", want: []pkg.Param{{Name: "string", Type: "string"}}},
		{probe: "probe_slice", want: []pkg.Param{{Name: "array", Type: "array"}}},
		{probe: "probe_map", want: []pkg.Param{{Name: "array", Type: "array"}}},
		{probe: "probe_mixed", want: []pkg.Param{{Name: "value", Type: "mixed"}}},
		{probe: "probe_pointer", want: []pkg.Param{{Name: "num", Type: "int"}}},
		{probe: "probe_error", want: []pkg.Param{{Name: "value", Type: "object"}}},
		{probe: "probe_array", want: []pkg.Param{{Name: "array", Type: "array"}}},
		{probe: "probe_noargs", want: []pkg.Param{}},
	} {
		t.Run(tt.probe, func(t *testing.T) {
			if got := funcs[tt.probe].Params; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Params = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestReflectReturnShapes(t *testing.T) {
	t.Parallel()
	funcs := reflectProbeFunctions(t)
	for probe, want := range map[string]string{
		"probe_context":   "string",
		"probe_variadic":  "string",
		"probe_pair":      "array",
		"probe_errpair":   "int",
		"probe_erroronly": "void",
		"probe_error":     "void",
		"probe_noargs":    "void",
		"probe_class":     "Time",
	} {
		t.Run(probe, func(t *testing.T) {
			if got := funcs[probe].Returns; got != want {
				t.Errorf("Returns = %q, want %q", got, want)
			}
		})
	}
}
