package ps_test

import (
	"io"
	"reflect"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	compat "github.com/titpetric/phpscript/stdlib/ps"
)

func TestRegexGroups(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	compat.RegisterCompat(rt)

	t.Run("pattern order", func(t *testing.T) {
		var got any
		count := callBinding(t, rt, "preg_match_all", `/(a)(b)/`, "ab ab", func(v any) { got = v }, nil, nil)
		if count != int64(2) {
			t.Fatalf("preg_match_all = %#v, want 2", count)
		}
		want := []any{
			[]string{"ab", "ab"},
			[]string{"a", "a"},
			[]string{"b", "b"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("matches = %#v, want %#v", got, want)
		}
	})

	t.Run("unmatched as null", func(t *testing.T) {
		flags, _ := rt.Const("PREG_UNMATCHED_AS_NULL")
		var got any
		callBinding(t, rt, "preg_match_all", `/(a)(b)?/`, "ab a", func(v any) { got = v }, flags, nil)
		want := []any{
			[]any{"ab", "a"},
			[]any{"a", "a"},
			[]any{"b", nil},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("matches = %#v, want %#v", got, want)
		}
	})

	t.Run("set order trims a trailing unmatched group", func(t *testing.T) {
		flags, _ := rt.Const("PREG_SET_ORDER")
		var got any
		callBinding(t, rt, "preg_match_all", `/(a)(b)?/`, "ab a", func(v any) { got = v }, flags, nil)
		want := []any{
			[]string{"ab", "a", "b"},
			[]string{"a", "a"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("matches = %#v, want %#v", got, want)
		}
	})

	t.Run("offset capture reports a byte offset", func(t *testing.T) {
		flags, _ := rt.Const("PREG_OFFSET_CAPTURE")
		var got any
		callBinding(t, rt, "preg_match", `/(?<=a)é/u`, "aéb", func(v any) { got = v }, flags, nil)
		want := []any{
			[]any{"é", int64(1)},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("matches = %#v, want %#v", got, want)
		}
	})
}
