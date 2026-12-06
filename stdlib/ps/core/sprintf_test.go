package core_test

import (
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib"
)

// throwable is the class a thrown value reports.
type throwable interface {
	ThrowableClass() string
}

// TestSprintf covers the argument coercion sprintf applies and the class each
// malformed format raises.
func TestSprintf(t *testing.T) {
	t.Parallel()
	rt := testutil.Runtime(t, io.Discard, runner.Options{})
	stdlib.Register(rt)
	sprintf, ok := rt.Callable("sprintf")
	if !ok {
		t.Fatal("sprintf is not registered")
	}

	t.Run("coerces arguments", func(t *testing.T) {
		tests := []struct {
			name   string
			format string
			args   []any
			want   string
		}{
			{name: "int through %s", format: "[%s]", args: []any{int64(42)}, want: "[42]"},
			{name: "float through %s", format: "[%s]", args: []any{1.5}, want: "[1.5]"},
			{name: "bool through %s", format: "[%s]", args: []any{true}, want: "[1]"},
			{name: "null through %s", format: "[%s]", args: []any{nil}, want: "[]"},
			{name: "numeric string through %d", format: "[%d]", args: []any{"42abc"}, want: "[42]"},
			{name: "float through %d", format: "[%d]", args: []any{3.9}, want: "[3]"},
			{name: "int through %.2f", format: "[%.2f]", args: []any{int64(3)}, want: "[3.00]"},
			{name: "negative through %u", format: "%u", args: []any{int64(-1)}, want: "18446744073709551615"},
			{name: "negative through %x", format: "%x", args: []any{int64(-1)}, want: "ffffffffffffffff"},
			{name: "argument number", format: `%2$s %1$s`, args: []any{"a", "b"}, want: "b a"},
			{name: "named padding", format: "%'x10s", args: []any{"abc"}, want: "xxxxxxxabc"},
			{name: "zero padding splits the sign", format: "%05d", args: []any{int64(-42)}, want: "-0042"},
			{name: "literal percent", format: "100%%", args: nil, want: "100%"},
			{name: "precision counts bytes", format: "%.2s", args: []any{"\xc3\xa9x"}, want: "\xc3\xa9"},
			{name: "exponent trims leading zero", format: "%e", args: []any{1234.5}, want: "1.234500e+3"},
			{name: "negative exponent trims leading zero", format: "%e", args: []any{0.00012}, want: "1.200000e-4"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				args := append([]any{tt.format}, tt.args...)
				got, err := sprintf(args...)
				if err != nil {
					t.Fatalf("sprintf(%q) returned %v", tt.format, err)
				}
				if got != tt.want {
					t.Errorf("sprintf(%q) = %q, want %q", tt.format, got, tt.want)
				}
			})
		}
	})

	t.Run("errors name the class", func(t *testing.T) {
		tests := []struct {
			name   string
			format string
			args   []any
			class  string
		}{
			{name: "unknown specifier", format: "%v", args: []any{int64(1)}, class: "ValueError"},
			{name: "missing argument", format: "%s %s", args: []any{"a"}, class: "ArgumentCountError"},
			{name: "argument number past the end", format: `%3$s`, args: []any{"a"}, class: "ArgumentCountError"},
			{name: "argument number zero", format: `%0$s`, args: []any{"a"}, class: "ValueError"},
			{name: "specifier missing at the end", format: "100%", args: []any{"a"}, class: "ValueError"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				args := append([]any{tt.format}, tt.args...)
				_, err := sprintf(args...)
				if err == nil {
					t.Fatalf("sprintf(%q) returned no error", tt.format)
				}
				thrown, ok := err.(throwable)
				if !ok {
					t.Fatalf("sprintf(%q) returned %T, want a throwable", tt.format, err)
				}
				if got := thrown.ThrowableClass(); got != tt.class {
					t.Errorf("ThrowableClass() = %q, want %q", got, tt.class)
				}
			})
		}
	})
}
