package table_test

import (
	"bytes"
	"strings"
	"testing"

	pkg "github.com/titpetric/phpscript/internal/table"
)

func TestTableRendersMarkdown(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	table := newSample(&buf, true)
	table.Flush()
	table.Summary("Passing %d", 1)

	want := strings.Join([]string{
		"| Status | File     | Line |",
		"| ------ | -------- | ---: |",
		"| PASS   | a.php    |      |",
		"| FAIL   | long.php |   12 |",
		"",
		"Passing 1",
		"",
	}, "\n")
	if got := buf.String(); got != want {
		t.Errorf("markdown table =\n%s\nwant\n%s", got, want)
	}
}

func TestTableRendersAnsi(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	table := newSample(&buf, false)
	table.Flush()
	table.Summary("Passing %d", 1)

	got := buf.String()
	for _, want := range []string{
		pkg.ColorSeparator + pkg.BoxTopLeft,
		pkg.ColorHeader + "Status",
		pkg.ColorGreen + "PASS",
		pkg.ColorRed + "FAIL",
		pkg.ColorHeader + "Passing 1",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ansi table does not contain %q:\n%q", want, got)
		}
	}

	lines := strings.Split(strings.TrimSpace(pkg.Strip(got)), "\n")
	for i, line := range lines[:5] {
		if pkg.Width(line) != pkg.Width(lines[0]) {
			t.Errorf("line %d has width %d, want %d:\n%s", i, pkg.Width(line), pkg.Width(lines[0]), got)
		}
	}
}

func TestTableRowKeepsCellsIntact(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	table := pkg.New(&buf, true, pkg.Column{Title: "Message"})
	table.Row(pkg.Text("got: a|b\nwant: c"))
	table.Flush()

	want := `| got: a\|b want: c |`
	if !strings.Contains(buf.String(), want) {
		t.Errorf("row = %q, want it to contain %q", buf.String(), want)
	}
}

func TestTableRowPadsShortRows(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	table := pkg.New(&buf, true, pkg.Column{Title: "A"}, pkg.Column{Title: "B"})
	table.Row(pkg.Text("one"))
	table.Row(pkg.Text("one"), pkg.Text("two"), pkg.Text("dropped"))
	table.Flush()

	got := buf.String()
	if !strings.Contains(got, "| one |     |") {
		t.Errorf("short row is not padded:\n%s", got)
	}
	if strings.Contains(got, "dropped") {
		t.Errorf("cell past the last column was printed:\n%s", got)
	}
}

func TestAlign(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		align    pkg.Align
		wantCell string
		wantRule string
	}{
		{name: "left", align: pkg.Left, wantCell: "| x      |", wantRule: "| ------ |"},
		{name: "right", align: pkg.Right, wantCell: "|      x |", wantRule: "| -----: |"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := pkg.New(&buf, true, pkg.Column{Title: "Header", Align: tt.align})
			table.Row(pkg.Text("x"))
			table.Flush()

			got := buf.String()
			if !strings.Contains(got, tt.wantCell) {
				t.Errorf("cell =\n%s\nwant a line containing %q", got, tt.wantCell)
			}
			if !strings.Contains(got, tt.wantRule) {
				t.Errorf("separator =\n%s\nwant a line containing %q", got, tt.wantRule)
			}
		})
	}

	if pkg.Left != 0 {
		t.Errorf("Left = %d, want the zero value so an unset Align is left", pkg.Left)
	}
	if pkg.Right == pkg.Left {
		t.Error("Right and Left are the same value")
	}
}

func TestCell(t *testing.T) {
	t.Parallel()
	if got := pkg.Text("plain"); got != (pkg.Cell{Text: "plain"}) {
		t.Errorf("pkg.Text(plain) = %+v, want an uncolored cell", got)
	}
	if got := pkg.Colored(pkg.ColorRed, "FAIL"); got != (pkg.Cell{Text: "FAIL", Color: pkg.ColorRed}) {
		t.Errorf("pkg.Colored(red, FAIL) = %+v", got)
	}

	var terminal bytes.Buffer
	ansiTable := pkg.New(&terminal, false, pkg.Column{Title: "Status"})
	ansiTable.Row(pkg.Colored(pkg.ColorRed, "FAIL"))
	ansiTable.Flush()
	if !strings.Contains(terminal.String(), pkg.ColorRed+"FAIL"+pkg.ColorReset) {
		t.Errorf("ansi row does not print the cell in its color:\n%q", terminal.String())
	}

	var markdown bytes.Buffer
	mdTable := pkg.New(&markdown, true, pkg.Column{Title: "Status"})
	mdTable.Row(pkg.Colored(pkg.ColorRed, "FAIL"))
	mdTable.Flush()
	if strings.Contains(markdown.String(), "\033") {
		t.Errorf("markdown row carries an escape sequence:\n%q", markdown.String())
	}
	if !strings.Contains(markdown.String(), "| FAIL   |") {
		t.Errorf("markdown row =\n%s\nwant the text padded to the header width", markdown.String())
	}

	var empty bytes.Buffer
	emptyTable := pkg.New(&empty, false, pkg.Column{Title: "Status"})
	emptyTable.Row(pkg.Colored(pkg.ColorRed, ""))
	emptyTable.Flush()
	if strings.Contains(empty.String(), pkg.ColorRed) {
		t.Errorf("an empty cell was colored:\n%q", empty.String())
	}
}

func newSample(buf *bytes.Buffer, markdown bool) *pkg.Table {
	table := pkg.New(buf, markdown,
		pkg.Column{Title: "Status"},
		pkg.Column{Title: "File"},
		pkg.Column{Title: "Line", Align: pkg.Right},
	)
	table.Row(pkg.Colored(pkg.ColorGreen, "PASS"), pkg.Colored(pkg.ColorAmber, "a.php"), pkg.Text(""))
	table.Row(pkg.Colored(pkg.ColorRed, "FAIL"), pkg.Colored(pkg.ColorAmber, "long.php"), pkg.Text("12"))
	return table
}
