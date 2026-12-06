package parser_test

import (
	"testing"

	"github.com/titpetric/phpscript/parser"
)

// TestNodeChunkBacksTheParser covers the allocator on a real parse: two
// parses of the same source build separate nodes and an AST cached by pointer
// never answers with another program's.
func TestNodeChunkBacksTheParser(t *testing.T) {
	t.Parallel()
	const src = `<?php echo 1 + 2;`
	first, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	second, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if first.Stmts[0] == second.Stmts[0] {
		t.Error("two parses returned the same statement node")
	}
}
