package compat_test

import (
	"io"
	"reflect"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/ps/compat"
)

// TestRegexp covers the preg_* surface compat.Register installs.
func TestRegexp(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	compat.Register(rt)

	t.Run("quote escapes", func(t *testing.T) {
		if got := callBinding(t, rt, "preg_quote", "a.b*c"); got != `a\.b\*c` {
			t.Errorf("preg_quote = %q, want a\\.b\\*c", got)
		}
		if got := callBinding(t, rt, "preg_quote", "a/b", "/"); got != `a\/b` {
			t.Errorf("preg_quote with a delimiter = %q, want a\\/b", got)
		}
		if got := callBinding(t, rt, "preg_quote", "plain"); got != "plain" {
			t.Errorf("preg_quote of plain text = %q, want it unchanged", got)
		}
	})

	t.Run("match writes groups", func(t *testing.T) {
		var written any
		got := callBinding(t, rt, "preg_match", `/(\d+)/`, "x42", func(v any) { written = v }, nil, nil)
		if got != int64(1) {
			t.Fatalf("preg_match = %#v, want 1", got)
		}
		matches, ok := written.([]string)
		if !ok {
			t.Fatalf("the matches reference holds %T, want a string list", written)
		}
		if len(matches) != 2 || matches[0] != "42" || matches[1] != "42" {
			t.Errorf("the matches reference holds %#v, want the match and its group", matches)
		}

		if got := callBinding(t, rt, "preg_match", `/z/`, "x42", func(v any) { written = v }, nil, nil); got != int64(0) {
			t.Errorf("preg_match with no match = %#v, want 0", got)
		}
	})

	t.Run("split no empty", func(t *testing.T) {
		all := callBinding(t, rt, "preg_split", `/,/`, "a,,b", nil, nil)
		if want := []string{"a", "", "b"}; !reflect.DeepEqual(all, want) {
			t.Errorf("preg_split = %#v, want %#v", all, want)
		}

		noEmpty, ok := rt.Const("PREG_SPLIT_NO_EMPTY")
		if !ok {
			t.Fatal("PREG_SPLIT_NO_EMPTY is not registered")
		}
		kept := callBinding(t, rt, "preg_split", `/,/`, "a,,b", nil, noEmpty)
		if want := []string{"a", "b"}; !reflect.DeepEqual(kept, want) {
			t.Errorf("preg_split with NO_EMPTY = %#v, want %#v", kept, want)
		}
	})
}
