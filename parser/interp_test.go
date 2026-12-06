package parser_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
)

// parseInterpExpr parses src as a single echo argument and returns the expression.
func parseInterpExpr(t *testing.T, src string) model.Expr {
	t.Helper()
	prog, err := parser.Parse("<?php echo " + src + ";")
	if err != nil {
		t.Fatalf("parse %s: %v", src, err)
	}
	echo, ok := prog.Stmts[0].(*model.Echo)
	if !ok {
		t.Fatalf("parse %s: got %T, want *model.Echo", src, prog.Stmts[0])
	}
	return echo.Args[0]
}

func describePart(e model.Expr) string {
	switch n := e.(type) {
	case *model.Lit:
		s, _ := n.Value.(string)
		return "lit:" + s
	case *model.Var:
		return "var:" + n.Name
	case *model.PropAccess:
		base, _ := n.Base.(*model.Var)
		return "prop:" + base.Name + ":" + n.Name
	case *model.Index:
		base, _ := n.Base.(*model.Var)
		switch key := n.Index.(type) {
		case *model.Lit:
			switch v := key.Value.(type) {
			case string:
				return "index:" + base.Name + ":" + v
			case int64:
				return "index:" + base.Name + ":" + string(rune('0'+v))
			}
		case *model.Var:
			return "indexvar:" + base.Name + ":" + key.Name
		}
	}
	return "?"
}

// TestInterpolation covers how a double-quoted literal lowers: a literal that
// embeds nothing stays a plain Lit, each embedded spelling becomes the AST the
// runtime expects, the source spelling survives for the formatter, and the
// spellings the scanner refuses are errors.
func TestInterpolation(t *testing.T) {
	t.Parallel()

	// A literal that embeds nothing must still parse to a plain Lit, under
	// either quote and with an escape or a dollar the escape kept literal.
	t.Run("literal stays a lit", func(t *testing.T) {
		for _, src := range []string{
			`"plain"`,
			`"with \n escape"`,
			`"\$name"`,
			`"$ name"`,
			`"trailing $"`,
			`'single $name'`,
			`'single {$name}'`,
			`""`,
		} {
			if _, ok := parseInterpExpr(t, src).(*model.Lit); !ok {
				t.Errorf("%s: got %T, want *model.Lit", src, parseInterpExpr(t, src))
			}
		}
	})

	// Each spelling lowers to the AST the runtime expects, in particular that a
	// bare word subscript becomes a string key, without a constant reference.
	t.Run("part shapes", func(t *testing.T) {
		tests := []struct {
			src   string
			parts []string
		}{
			{`"$name"`, []string{"var:name"}},
			{`"a$name"`, []string{"lit:a", "var:name"}},
			{`"$a$b"`, []string{"var:a", "var:b"}},
			{`"$row[id]"`, []string{"index:row:id"}},
			{`"$row[0]"`, []string{"index:row:0"}},
			{`"$row[$i]"`, []string{"indexvar:row:i"}},
			{`"$obj->prop"`, []string{"prop:obj:prop"}},
			{`"$obj->prop->more"`, []string{"prop:obj:prop", "lit:->more"}},
			{`"{$name}"`, []string{"var:name"}},
			{`"x{$name}y"`, []string{"lit:x", "var:name", "lit:y"}},
		}

		for _, tt := range tests {
			e := parseInterpExpr(t, tt.src)
			interp, ok := e.(*model.Interp)
			if !ok {
				t.Errorf("%s: got %T, want *model.Interp", tt.src, e)
				continue
			}
			got := make([]string, 0, len(interp.Parts))
			for _, part := range interp.Parts {
				got = append(got, describePart(part))
			}
			if strings.Join(got, "|") != strings.Join(tt.parts, "|") {
				t.Errorf("%s: got %v, want %v", tt.src, got, tt.parts)
			}
		}
	})

	// The guarantee the formatter relies on: it prints the literal back from
	// Raw and re-encodes nothing. A rewrite cannot change the spelling of an
	// embedded expression the author chose.
	t.Run("source spelling", func(t *testing.T) {
		for _, src := range []string{`"a $b c"`, `"{$a['k']}"`, `"$a[k]\n"`} {
			e := parseInterpExpr(t, src)
			interp, ok := e.(*model.Interp)
			if !ok {
				t.Fatalf("%s: got %T, want *model.Interp", src, e)
			}
			if interp.Raw != src {
				t.Errorf("%s: Raw is %q, want the source spelling", src, interp.Raw)
			}
		}
	})

	// ${name} and ${name[sub]}, the variable and subscript.
	t.Run("dollar brace", func(t *testing.T) {
		for _, src := range []string{
			`"${name}"`,
			`"${arr['k']}"`,
			`"${arr[2]}"`,
			`"${arr[$i]}"`,
			`"x${name}y"`,
		} {
			if _, err := parser.Parse("<?php echo " + src + ";"); err != nil {
				t.Errorf("%s: %v", src, err)
			}
		}
	})

	// The spellings the scanner refuses outright, never guessing at any. A
	// guess would otherwise produce a literal the author did not write.
	t.Run("errors", func(t *testing.T) {
		tests := []struct {
			src  string
			want string
		}{
			{`"${'na' . 'me'}"`, "needs $$name"},
			{`"${name"`, "needs $$name"},
			{`"$a[k"`, "unterminated ["},
			{`"{$a[0]"`, "unterminated string in {$...}"},
			{`"$a[k()]"`, "is not a simple subscript"},
		}
		for _, tt := range tests {
			_, err := parser.Parse("<?php echo " + tt.src + ";")
			if err == nil {
				t.Errorf("%s: parsed, want an error", tt.src)
				continue
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("%s: got %q, want it to mention %q", tt.src, err, tt.want)
			}
		}
	})
}
