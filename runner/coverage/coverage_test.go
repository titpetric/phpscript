package coverage_test

import (
	"strings"
	"testing"

	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/parser"
	"github.com/titpetric/phpscript/runner/coverage"
)

func TestParseMode(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  coverage.Mode
	}{
		{"", coverage.DefaultMode},
		{"count", coverage.ModeCount},
		{"atomic", coverage.ModeAtomic},
	} {
		got, err := coverage.ParseMode(tt.value)
		if err != nil {
			t.Errorf("ParseMode(%q) error: %v", tt.value, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseMode(%q) = %q, want %q", tt.value, got, tt.want)
		}
	}
	if _, err := coverage.ParseMode("bogus"); err == nil {
		t.Error("ParseMode(\"bogus\") answered no error")
	}
}

func collect(t *testing.T, filename, src string, count int) *coverage.Collector {
	t.Helper()
	program, err := parser.Parse(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c := coverage.New()
	c.Register(filename, program)
	for statement := range program.SourceSpans {
		for range count {
			c.Hit(statement)
		}
	}
	return c
}

const collectorSource = `<?php
$a = 1;
echo $a;
function helper() { return 2; }
class Thing { public function method() { return 3; } }
interface Shape {}
`

func TestNew(t *testing.T) {
	t.Parallel()
	c := collect(t, "app.php", collectorSource, 0)

	if files := c.Files(); len(files) != 1 || files[0] != "app.php" {
		t.Errorf("files = %v, want app.php", files)
	}
	for _, block := range c.Blocks() {
		if block.Count != 0 {
			t.Errorf("line %d count = %d, want the zero baseline", block.StartLine, block.Count)
		}
	}
	if got := len(c.Blocks()); got != 4 {
		t.Errorf("blocks = %+v, want the four executable statements", c.Blocks())
	}
}

func TestCollector(t *testing.T) {
	t.Parallel()
	c := collect(t, "app.php", collectorSource, 2)
	for _, block := range c.Blocks() {
		if block.Count != 2 {
			t.Errorf("line %d count = %d, want 2", block.StartLine, block.Count)
		}
	}

	empty := collect(t, "app.php", collectorSource, 0)
	if got := coverage.Percent(coverage.Columns(empty.Blocks(), func(string) []string { return nil })); got != 0 {
		t.Errorf("uncounted percent = %v, want 0", got)
	}
}

func TestCollector_Seal(t *testing.T) {
	t.Parallel()
	c := collect(t, "app.php", collectorSource, 1)
	before := c.Blocks()
	c.Seal()
	c.Seal()
	after := c.Blocks()
	if len(after) != len(before) {
		t.Fatalf("blocks after seal = %d, want %d", len(after), len(before))
	}
	for i := range before {
		if after[i] != before[i] {
			t.Errorf("block %d = %+v after seal, want %+v", i, after[i], before[i])
		}
	}
}

func TestCollector_Functions(t *testing.T) {
	t.Parallel()
	funcs := collect(t, "app.php", collectorSource, 1).Functions()

	names := map[string]coverage.FuncSpan{}
	for _, fn := range funcs {
		names[fn.Name] = fn
	}
	for _, want := range []string{"helper", "Thing::method"} {
		fn, ok := names[want]
		if !ok {
			t.Errorf("%s is not registered, got %v", want, funcs)
			continue
		}
		if fn.File != "app.php" || fn.StartLine < 1 || fn.EndLine < fn.StartLine {
			t.Errorf("%s span = %+v", want, fn)
		}
	}
	if len(funcs) != 2 {
		t.Errorf("functions = %+v, want the two declarations with a body", funcs)
	}
}

func TestCollector_Register(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(collectorSource)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c := coverage.New()
	c.Register("app.php", program)
	for statement := range program.SourceSpans {
		c.Hit(statement)
	}
	c.Register("app.php", program)

	for _, block := range c.Blocks() {
		if block.Count != 1 {
			t.Errorf("line %d count = %d after a second Register, want 1", block.StartLine, block.Count)
		}
	}
}

func TestCollector_RecordCounts(t *testing.T) {
	t.Parallel()
	program, err := parser.Parse(collectorSource)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var echo model.Stmt
	for statement := range program.SourceSpans {
		if _, ok := statement.(*model.Echo); ok {
			echo = statement
			break
		}
	}
	if echo == nil {
		t.Fatal("no echo statement parsed")
	}
	line := program.SourceSpans[echo].Start

	for _, tc := range []struct {
		mode  coverage.Mode
		count int
		want  int
	}{
		{coverage.ModeCount, 3, 3},
		{coverage.ModeAtomic, 3, 1},
	} {
		c := coverage.NewMode(tc.mode)
		c.Register("app.php", program)
		c.RecordCounts([]model.Stmt{echo}, []int64{int64(tc.count)})
		for _, block := range c.Blocks() {
			want := 0
			if block.StartLine == line {
				want = tc.want
			}
			if block.Count != want {
				t.Errorf("%s: line %d count = %d, want %d", tc.mode, block.StartLine, block.Count, want)
			}
		}
	}
}

func TestName(t *testing.T) {
	t.Parallel()
	for _, tc := range [][2]string{
		{"/app.php", "app.php"},
		{"app.php", "app.php"},
		{"public/index.php", "public/index.php"},
		{"", ""},
	} {
		if got := coverage.Name(tc[0]); got != tc[1] {
			t.Errorf("Name(%q) = %q, want %q", tc[0], got, tc[1])
		}
	}

	a := coverage.NewAggregator()
	a.Add(collect(t, "/app.php", aggregatorSource, 1))
	a.Add(collect(t, "app.php", aggregatorSource, 1))
	if files := a.Files(); len(files) != 1 {
		t.Errorf("files = %v, want the two spellings folded into one", files)
	}
}

func TestCollectorMode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		mode coverage.Mode
		want int
	}{
		{coverage.ModeCount, 3},
		{coverage.ModeAtomic, 1},
	} {
		program, err := parser.Parse("<?php\necho 1;\n")
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		c := coverage.NewMode(tc.mode)
		c.Register("app.php", program)
		for statement := range program.SourceSpans {
			for range 3 {
				c.Hit(statement)
			}
		}
		var out strings.Builder
		if err := coverage.WriteProfile(&out, coverage.Columns(c.Blocks(), func(string) []string { return nil }), tc.mode); err != nil {
			t.Fatalf("WriteProfile: %v", err)
		}
		if !strings.HasPrefix(out.String(), "mode: "+string(tc.mode)+"\n") {
			t.Errorf("profile header = %q, want mode %s", out.String(), tc.mode)
		}
		for _, block := range c.Blocks() {
			if block.Count != tc.want {
				t.Errorf("mode %s: line %d count = %d, want %d", tc.mode, block.StartLine, block.Count, tc.want)
			}
		}
	}
}

func benchCollector(b *testing.B, mode coverage.Mode) (*coverage.Collector, model.Stmt) {
	b.Helper()
	program, err := parser.Parse("<?php\n$a = 1;\necho $a;\n")
	if err != nil {
		b.Fatalf("parse: %v", err)
	}
	c := coverage.NewMode(mode)
	c.Register("app.php", program)
	var stmt model.Stmt
	for s := range program.SourceSpans {
		stmt = s
		break
	}
	return c, stmt
}

func BenchmarkCollectorHitCount(b *testing.B) {
	c, stmt := benchCollector(b, coverage.ModeCount)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Hit(stmt)
	}
}

func BenchmarkCollectorHitAtomic(b *testing.B) {
	c, stmt := benchCollector(b, coverage.ModeAtomic)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Hit(stmt)
	}
}
