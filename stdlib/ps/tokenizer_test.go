package ps_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

func TestTokenizerConstants(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	ids := parser.TokenIDs()
	if len(ids) == 0 {
		t.Fatal("the tokenizer reports no ids at all")
	}

	for name, id := range ids {
		value, ok := rt.Const(name)
		if !ok {
			t.Errorf("%s is not a defined constant", name)
			continue
		}
		if value != int64(id) {
			t.Errorf("%s = %#v, want int64(%d)", name, value, id)
		}
	}
}

func TestTokenName(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)

	fn, ok := rt.Callable("token_name")
	if !ok {
		t.Fatal("token_name is not registered")
	}

	for name, id := range parser.TokenIDs() {
		got, err := fn(int64(id))
		if err != nil {
			t.Fatalf("token_name(%d): %v", id, err)
		}
		if got != name {
			t.Errorf("token_name(%d) = %#v, want %q", id, got, name)
		}
	}

	got, err := fn(int64(-1))
	if err != nil {
		t.Fatalf("token_name(-1): %v", err)
	}
	if got != "UNKNOWN" {
		t.Errorf("token_name(-1) = %#v, want \"UNKNOWN\"", got)
	}
}
