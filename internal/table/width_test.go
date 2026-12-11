package table_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/internal/table"
)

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
