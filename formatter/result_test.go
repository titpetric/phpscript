package formatter_test

import (
	"errors"
	"testing"

	"github.com/titpetric/phpscript/formatter"
)

// TestResult covers the two outcomes the formatter reports per file. Skipped
// holds the reason and is nil for a formatted file; a caller reads one field
// to tell a rewrite from a refusal.
func TestResult(t *testing.T) {
	t.Parallel()
	formatted := formatter.Result{Path: "a.php", Changed: true}
	if formatted.Skipped != nil {
		t.Errorf("a formatted file carries a skip reason: %v", formatted.Skipped)
	}

	reason := errors.New("parse error")
	skipped := formatter.Result{Path: "b.php", Skipped: reason}
	if skipped.Changed {
		t.Error("a skipped file is reported as changed")
	}
	if !errors.Is(skipped.Skipped, reason) {
		t.Errorf("Skipped = %v, want the reason it was given", skipped.Skipped)
	}

	// A file the formatter read and found nothing to change in is neither
	// changed nor skipped.
	unchanged := formatter.Result{Path: "c.php"}
	if unchanged.Changed || unchanged.Skipped != nil {
		t.Errorf("an unchanged file reports as %+v", unchanged)
	}
}
