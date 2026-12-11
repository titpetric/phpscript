package ps_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	compat "github.com/titpetric/phpscript/stdlib/ps"
)

func TestPCRECompile(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	compat.RegisterCompat(rt)

	for _, test := range []struct {
		name    string
		pattern string
		subject string
		want    any
	}{
		{name: "case insensitive flag", pattern: "/HeLLo/i", subject: "hello", want: int64(1)},
		{name: "lookahead", pattern: "/foo(?=bar)/", subject: "foobar", want: int64(1)},
		{name: "lookahead misses", pattern: "/foo(?=bar)/", subject: "foobaz", want: int64(0)},
		{name: "backreference", pattern: `/(\w+)\s\1/`, subject: "hello hello", want: int64(1)},
		{name: "brace delimiter", pattern: "{foo}", subject: "barfoo", want: int64(1)},
		{name: "sanitised escape", pattern: `/a\_b/`, subject: "a_b", want: int64(1)},
		{name: "dotall flag", pattern: "/a.b/s", subject: "a\nb", want: int64(1)},
		{name: "extended flag", pattern: "/ a b /x", subject: "ab", want: int64(1)},
		{name: "invalid pattern", pattern: "/(/", subject: "x", want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := callBinding(t, rt, "preg_match", test.pattern, test.subject, nil, nil, nil); got != test.want {
				t.Errorf("preg_match(%q, %q) = %#v, want %#v", test.pattern, test.subject, got, test.want)
			}
		})
	}
}

func TestPCReplacement(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	compat.RegisterCompat(rt)

	for _, replacement := range []string{`\2\1`, `$2$1`} {
		if got, want := callBinding(t, rt, "preg_replace", `/(a)(b)/`, replacement, "ab"), "ba"; got != want {
			t.Errorf("preg_replace with %q = %q, want %q", replacement, got, want)
		}
	}
}
