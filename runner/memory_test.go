package runner_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
	rt "github.com/titpetric/phpscript/runner"
)

// TestEstimateValueSize covers the shallow estimate charged for each binding's
// result. A scalar costs its width; a string costs its header plus its bytes.
// A collection costs its header plus one level of entries, and the walk reading
// a deeper graph is not this one.
func TestEstimateValueSize(t *testing.T) {
	t.Parallel()

	t.Run("values", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			value any
			want  int64
		}{
			{"nil", nil, 0},
			{"a bool", true, 1},
			{"an int64", int64(1), 8},
			{"a float64", 1.5, 8},
			{"an int32", int32(1), 4},
			{"an int16", int16(1), 2},
			{"an int8", int8(1), 1},
			{"an empty string", "", 16},
			{"a string", "abcd", 20},
			{"bytes", []byte("abcd"), 28},
		} {
			if got := rt.EstimateValueSize(tc.value); got != tc.want {
				t.Errorf("%s: EstimateValueSize() = %d, want %d", tc.name, got, tc.want)
			}
		}
	})

	t.Run("one level", func(t *testing.T) {
		deep := model.NewArray()
		leaf := model.NewArray()
		leaf.Append("abcdefghijklmnop")
		deep.Append(leaf)

		shallow := model.NewArray()
		shallow.Append(model.NewArray())

		if rt.EstimateValueSize(deep) != rt.EstimateValueSize(shallow) {
			t.Errorf("the estimate reached below one level: %d against %d", rt.EstimateValueSize(deep), rt.EstimateValueSize(shallow))
		}
	})

	t.Run("elements", func(t *testing.T) {
		filled := model.NewArray()
		filled.Append("abcdefgh")

		// EstimateValueSize([]any{v}) is the slice header plus one shallow
		// element, so the total reads the per-entry cost.
		for _, tc := range []struct {
			name  string
			value any
			want  int64
		}{
			{"nil", nil, 32},
			{"a bool", false, 25},
			{"an int64", int64(1), 32},
			{"a string", "abcd", 44},
			{"bytes", []byte("abcd"), 52},
			{"an array", filled, 88},
			{"an empty array", model.NewArray(), 88},
			{"an object", model.NewObject(nil), 88},
			{"a host value", &rt.Scope{}, 40},
		} {
			if got := rt.EstimateValueSize([]any{tc.value}); got != tc.want {
				t.Errorf("%s: EstimateValueSize([]any) = %d, want %d", tc.name, got, tc.want)
			}
		}
	})
}
