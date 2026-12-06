package parser_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
)

// TestLexer covers the lexer's contribution to a successful parse: PHP's
// integer and float spellings, the bases a prefix selects, the literal too
// large for an int, and the refusal of a character the scanner cannot place.
func TestLexer(t *testing.T) {
	t.Parallel()

	// PHP's integer and float spellings, and the value the runtime receives.
	// The literal too large for an int widens to a float, never rejecting it.
	t.Run("number literals", func(t *testing.T) {
		cases := []struct {
			src  string
			want any
		}{
			{"1", int64(1)},
			{"017", int64(15)},
			{"0o17", int64(15)},
			{"0x1F", int64(31)},
			{"0XdeadBEEF", int64(3735928559)},
			{"0b1010", int64(10)},
			{"1_000_000", int64(1000000)},
			{"1.5", 1.5},
			{"1.", 1.0},
			{"1e3", float64(1000)},
			{"1E-3", 0.001},
			{"1.5e+10", 1.5e+10},
			// A hex literal owns its digits: the "e" in 0x1e is a digit. A
			// hex literal has no exponent.
			{"0x1e", int64(30)},
			{"9223372036854775808", float64(9223372036854775808)},
		}
		for _, c := range cases {
			program, err := parser.Parse("<?php echo " + c.src + ";")
			if err != nil {
				t.Errorf("%q: %v", c.src, err)
				continue
			}
			lit, ok := program.Stmts[0].(*model.Echo).Args[0].(*model.Lit)
			if !ok {
				t.Errorf("%q: got %T, want *model.Lit", c.src, program.Stmts[0])
				continue
			}
			if lit.Value != c.want {
				t.Errorf("%q: got %#v, want %#v", c.src, lit.Value, c.want)
			}
		}
	})

	t.Run("unknown character", func(t *testing.T) {
		if _, err := parser.Parse("<?php \x01"); err == nil {
			t.Fatal("expected an error for an unsupported character")
		}
	})
}
