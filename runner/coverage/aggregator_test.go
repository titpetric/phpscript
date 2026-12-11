package coverage_test

import (
	"testing"

	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner/coverage"
)

const aggregatorSource = `<?php
$a = 1;
echo $a;
function helper() { return 2; }
`

func TestAggregator_Add(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	a.Add(collect(t, "app.php", aggregatorSource, 1))
	a.Add(collect(t, "app.php", aggregatorSource, 2))

	for _, block := range a.Blocks() {
		if block.Count != 3 {
			t.Errorf("line %d count = %d, want 1 + 2", block.StartLine, block.Count)
		}
	}
	if files := a.Files(); len(files) != 1 || files[0] != "app.php" {
		t.Errorf("files = %v, want app.php once", files)
	}
}

func TestAggregator_Blocks(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	a.Add(collect(t, "two.php", aggregatorSource, 1))
	a.Add(collect(t, "one.php", aggregatorSource, 1))

	blocks := a.Blocks()
	if len(blocks) != 6 {
		t.Fatalf("blocks = %+v, want three per file", blocks)
	}
	for i, block := range blocks {
		if block.NumStmt != 1 {
			t.Errorf("line %d numstmt = %d, want 1", block.StartLine, block.NumStmt)
		}
		if i > 0 && blocks[i-1].File > block.File {
			t.Errorf("blocks are not sorted by file: %v", blocks)
		}
		if i > 0 && blocks[i-1].File == block.File && blocks[i-1].StartLine > block.StartLine {
			t.Errorf("blocks are not sorted by position: %v", blocks)
		}
	}
}

func TestAggregator_Functions(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	a.Add(collect(t, "app.php", aggregatorSource, 1))
	a.Add(collect(t, "app.php", aggregatorSource, 1))

	funcs := a.Functions()
	if len(funcs) != 1 || funcs[0].Name != "helper" || funcs[0].File != "app.php" {
		t.Fatalf("functions = %+v, want helper once", funcs)
	}
	if funcs[0].StartLine != 4 || funcs[0].EndLine < funcs[0].StartLine {
		t.Errorf("helper span = %d..%d, want the declaration line", funcs[0].StartLine, funcs[0].EndLine)
	}
}

func TestAggregator_Empty(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	if !a.Empty() {
		t.Fatal("a new aggregator is not empty")
	}
	a.Add(collect(t, "app.php", aggregatorSource, 0))
	if a.Empty() {
		t.Error("an aggregator holding a registered file reports empty")
	}
}

func TestAggregator(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	for range 10 {
		a.Add(collect(t, "app.php", aggregatorSource, 1))
	}
	blocks := a.Blocks()
	if len(blocks) != 3 {
		t.Fatalf("blocks = %d after ten parses, want 3", len(blocks))
	}
	for _, block := range blocks {
		if block.Count != 10 {
			t.Errorf("line %d count = %d, want 10", block.StartLine, block.Count)
		}
	}
}

func TestAggregator_Files(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	a.Add(collect(t, "one.php", aggregatorSource, 1))
	a.Add(collect(t, "two.php", aggregatorSource, 1))

	if got := len(a.Blocks()); got != 6 {
		t.Errorf("blocks = %d, want three per file", got)
	}
	files := a.Files()
	if len(files) != 2 || files[0] != "one.php" || files[1] != "two.php" {
		t.Errorf("files = %v, want both, sorted", files)
	}
}

func TestNewAggregator(t *testing.T) {
	t.Parallel()
	a := coverage.NewAggregator()
	a.Add(nil)
	if !a.Empty() {
		t.Error("a nil collector folded something in")
	}
}

func collectWith(t *testing.T, filename, src string, hits int, mode coverage.Mode) *coverage.Collector {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c := coverage.NewMode(mode)
	c.Register(filename, program)
	for statement := range program.SourceSpans {
		for range hits {
			c.Hit(statement)
		}
	}
	return c
}

func TestAggregatorMode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		mode coverage.Mode
		want int
	}{
		{coverage.ModeCount, 3},
		{coverage.ModeAtomic, 1},
	} {
		a := coverage.NewAggregatorMode(tc.mode)
		a.Add(collectWith(t, "app.php", aggregatorSource, 1, tc.mode))
		a.Add(collectWith(t, "app.php", aggregatorSource, 2, tc.mode))
		for _, block := range a.Blocks() {
			if block.Count != tc.want {
				t.Errorf("mode %s: line %d count = %d, want %d", tc.mode, block.StartLine, block.Count, tc.want)
			}
		}
	}
}
