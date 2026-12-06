package runner_test

import (
	"strings"
	"testing"

	rt "github.com/titpetric/phpscript/runner"
)

// runGlobals runs src on a runtime holding the named Go values and answers
// what it printed.
func runGlobals(t *testing.T, globals map[string]any, src string) (string, error) {
	t.Helper()
	return runGlobalsWith(t, globals, nil, src)
}

// runGlobalsWith runs src after setup installs the runtime's bindings.
func runGlobalsWith(t *testing.T, globals map[string]any, setup func(*rt.Runtime), src string) (string, error) {
	t.Helper()
	var out strings.Builder
	r := mustNew(t, &out, rt.Options{})
	for name, value := range globals {
		r.SetGlobal(name, value)
	}
	if setup != nil {
		setup(r)
	}
	program, err := r.Load(src)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	err = r.Run(program)
	return out.String(), err
}

// TestAssignGo covers the writes a script makes into a binding's native Go
// values: map keys, slice elements, struct fields, and the `unset` form.
func TestAssignGo(t *testing.T) {
	t.Parallel()

	t.Run("index", func(t *testing.T) {
		counts := map[string]int{"n": 1}
		if _, err := runGlobals(t, map[string]any{"counts": counts},
			`<?php $counts["n"] = 7; $counts["added"] = 2;`); err != nil {
			t.Fatalf("a map write failed: %v", err)
		}
		if counts["n"] != 7 || counts["added"] != 2 {
			t.Errorf("the map holds %v, want the written values", counts)
		}

		names := []string{"a", "b"}
		if _, err := runGlobals(t, map[string]any{"names": names},
			`<?php $names[1] = "edited";`); err != nil {
			t.Fatalf("a slice write failed: %v", err)
		}
		if names[1] != "edited" {
			t.Errorf("the slice holds %q, want the written value", names[1])
		}

		if _, err := runGlobals(t, map[string]any{"names": names},
			`<?php $names[5] = "lost";`); err == nil {
			t.Error("an out-of-range slice index reported no error")
		}

		var nilMap map[string]int
		if _, err := runGlobals(t, map[string]any{"nilMap": nilMap},
			`<?php $nilMap["n"] = 1;`); err == nil {
			t.Error("a write to a nil map reported no error")
		}
		if _, err := runGlobals(t, map[string]any{"scalar": int64(1)},
			`<?php $scalar[0] = "x";`); err == nil {
			t.Error("a write into a scalar reported no error")
		}
	})

	t.Run("unset", func(t *testing.T) {
		counts := map[string]int{"n": 1, "m": 2}
		if _, err := runGlobals(t, map[string]any{"counts": counts},
			`<?php unset($counts["n"]);`); err != nil {
			t.Fatalf("unset on a map: %v", err)
		}
		if _, held := counts["n"]; held {
			t.Error("the map still holds the deleted key")
		}

		// A slice cannot hold a hole and the runtime renumbers the rest for
		// the variable it reads from. The host's slice keeps its entries.
		out, err := runGlobals(t, map[string]any{"names": []string{"a", "b", "c"}},
			`<?php unset($names[1]); echo $names[0], $names[1];`)
		if err != nil {
			t.Fatalf("unset on a slice: %v", err)
		}
		if want := "ac"; out != want {
			t.Errorf("the reslice printed %q, want %q", out, want)
		}

		if _, err := runGlobals(t, map[string]any{"names": []string{"a"}},
			`<?php unset($names[9]);`); err != nil {
			t.Errorf("an out-of-range unset reported %v, want no error", err)
		}
		if _, err := runGlobals(t, map[string]any{"scalar": "text"},
			`<?php unset($scalar[0]);`); err != nil {
			t.Errorf("an unset on a scalar reported %v, want no error", err)
		}
	})

	t.Run("field", func(t *testing.T) {
		type record struct {
			Value      string
			IsReadonly bool
		}
		rec := &record{Value: "before"}
		if _, err := runGlobals(t, map[string]any{"rec": rec}, `<?php $rec->value = "after";`); err != nil {
			t.Fatalf("a field write failed: %v", err)
		}
		if rec.Value != "after" {
			t.Errorf("the field holds %q, want the written value", rec.Value)
		}

		// The snake_case spelling resolves the idiomatic Go name.
		if _, err := runGlobals(t, map[string]any{"rec": rec}, `<?php $rec->is_readonly = true;`); err != nil {
			t.Fatalf("the folded spelling failed: %v", err)
		}
		if !rec.IsReadonly {
			t.Error("the folded field was not written")
		}

		if _, err := runGlobals(t, map[string]any{"rec": rec}, `<?php $rec->absent = 1;`); err == nil {
			t.Error("a missing field reported no error")
		}
		if _, err := runGlobals(t, map[string]any{"rec": record{}}, `<?php $rec->value = "x";`); err == nil {
			t.Error("an unaddressable struct value reported no error")
		}
		var nilRec *record
		if _, err := runGlobals(t, map[string]any{"rec": nilRec}, `<?php $rec->value = "x";`); err == nil {
			t.Error("a nil base reported no error")
		}
		if _, err := runGlobals(t, map[string]any{"rec": rec}, `<?php $rec->is_readonly = 1;`); err == nil {
			t.Error("an inconvertible value reported no error")
		}
	})
}
