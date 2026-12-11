package formatter_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/titpetric/phpscript/formatter"
)

func TestSkipError(t *testing.T) {
	t.Parallel()
	reason := errors.New("unexpected token")
	err := &formatter.SkipError{Path: "src/index.php", Reason: reason}

	if got, want := err.Error(), "src/index.php: unexpected token"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(err, reason) {
		t.Error("errors.Is does not reach the reason, so Unwrap is not wired")
	}
	if got := err.Unwrap(); got != reason {
		t.Errorf("Unwrap() = %v, want the reason", got)
	}

	wrapped := fmt.Errorf("formatting: %w", err)
	var skip *formatter.SkipError
	if !errors.As(wrapped, &skip) {
		t.Fatal("errors.As did not find the SkipError through a wrapper")
	}
	if skip.Path != "src/index.php" {
		t.Errorf("the unwrapped error names %q", skip.Path)
	}
}
