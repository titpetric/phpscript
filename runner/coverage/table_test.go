package coverage_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner/coverage"
)

// TestStatementTable covers the statement lookup through the exported
// collector: a hit records a registered statement, a hit on an unregistered
// statement records nothing, a repeated register keeps the entry already
// there, and every entry survives the table outgrowing its first allocation.
func TestStatementTable(t *testing.T) {
	t.Parallel()

	t.Run("lookup", func(t *testing.T) {
		program, err := parser.Parse("<?php\necho 1;\n")
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		c := coverage.New()
		c.Register("a.php", program)
		for statement := range program.SourceSpans {
			c.Hit(statement)
		}
		blocks := c.Blocks()
		if len(blocks) != 1 || blocks[0].Count != 1 {
			t.Fatalf("blocks = %+v, want the one registered statement counted once", blocks)
		}

		// A statement from a program the collector never registered answers nothing.
		other, err := parser.Parse("<?php\necho 2;\n")
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		for statement := range other.SourceSpans {
			c.Hit(statement)
		}
		if blocks := c.Blocks(); len(blocks) != 1 || blocks[0].Count != 1 {
			t.Errorf("blocks = %+v, want an unregistered hit ignored", blocks)
		}

		// A second register keeps the count the first one left.
		c.Register("a.php", program)
		if blocks := c.Blocks(); len(blocks) != 1 || blocks[0].Count != 1 {
			t.Errorf("blocks = %+v after a second Register, want the count kept", blocks)
		}
	})

	// A table that outgrew its first allocation keeps every entry.
	t.Run("grow", func(t *testing.T) {
		program, err := parser.Parse("<?php\n" + strings.Repeat("echo 1;\n", 1000))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		c := coverage.New()
		c.Register("file.php", program)
		for statement := range program.SourceSpans {
			c.Hit(statement)
		}
		blocks := c.Blocks()
		if len(blocks) != 1000 {
			t.Fatalf("blocks = %d, want 1000", len(blocks))
		}
		for _, block := range blocks {
			if block.Count != 1 {
				t.Errorf("line %d count = %d after growth, want 1", block.StartLine, block.Count)
			}
		}
	})
}
