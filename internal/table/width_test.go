package table_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/internal/table"
)

// TestWidth covers the measurement every column size rests on: plain text
// measures its rune count; a colour code measures nothing; a box drawing rune
// measures one cell.
func TestWidth(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value string
		want  int
	}{
		{"", 0},
		{"PASS", 4},
		{pkg.ColorGreen + "PASS" + pkg.ColorReset, 4},
		{pkg.BoxVertical + " a " + pkg.BoxVertical, 5},
	} {
		if got := pkg.Width(tc.value); got != tc.want {
			t.Errorf("Width(%q) = %d, want %d", tc.value, got, tc.want)
		}
	}
}

// TestStrip covers the plain reading of a coloured cell. A redirected table,
// or a test comparing against literal text, both read the plain form.
func TestStrip(t *testing.T) {
	t.Parallel()
	coloured := pkg.ColorAmber + "SKIP" + pkg.ColorReset
	if got, want := pkg.Strip(coloured), "SKIP"; got != want {
		t.Errorf("Strip(%q) = %q, want %q", coloured, got, want)
	}
	if got, want := pkg.Strip("plain"), "plain"; got != want {
		t.Errorf("Strip(%q) = %q, want %q", "plain", got, want)
	}
}

// TestTruncate covers the cut a cell wider than its column takes: the result
// measures the column width. A string already that narrow comes back whole.
func TestTruncate(t *testing.T) {
	t.Parallel()
	if got, want := pkg.Truncate("abcdef", 3), "abc"; got != want {
		t.Errorf("Truncate(abcdef, 3) = %q, want %q", got, want)
	}
	if got, want := pkg.Truncate("ab", 5), "ab"; got != want {
		t.Errorf("Truncate(ab, 5) = %q, want %q", got, want)
	}
	if got := pkg.Width(pkg.Truncate(pkg.ColorRed+"abcdef"+pkg.ColorReset, 4)); got != 4 {
		t.Errorf("a coloured cell cut to 4 measures %d, want 4", got)
	}
}
