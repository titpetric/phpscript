package expr_test

import (
	"testing"

	"github.com/titpetric/phpscript/runner/expr"
)

func TestBoundVar(t *testing.T) {
	t.Parallel()
	variable := expr.BoundVar{Name: "total", Slot: 2}
	if variable.Const {
		t.Error("a $name was recorded as a bare name")
	}
	if variable.Slot != 2 {
		t.Errorf("Slot = %d, want 2", variable.Slot)
	}

	constant := expr.BoundVar{Name: "PHP_EOL", Const: true, Slot: 0}
	if !constant.Const {
		t.Error("a bare name was recorded as a variable")
	}

	if zero := (expr.BoundVar{}); zero.Name != "" || zero.Slot != 0 {
		t.Errorf("the zero BoundVar is not empty: %+v", zero)
	}
}
