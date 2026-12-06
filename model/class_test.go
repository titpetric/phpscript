package model_test

import (
	"testing"

	"github.com/titpetric/phpscript/model"
)

// TestClass covers reading a declaration back from a class. A caller reads it
// when the name alone is not enough: the formatter prints the visibility and the
// type hint an author wrote. The runtime refuses a write to a private property
// from outside.
//
// A name the class does not declare answers the zero Field and false, which
// separates an undeclared property from one declared without a visibility.
func TestClass(t *testing.T) {
	t.Parallel()
	class := &model.Class{
		Name: "Invoice",
		Fields: []model.Field{
			{Name: "total", Visibility: "public", Type: "int"},
			{Name: "secret", Visibility: "private"},
		},
	}

	t.Run("field", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			found      bool
			visibility string
			hint       string
		}{
			{name: "total", found: true, visibility: "public", hint: "int"},
			{name: "secret", found: true, visibility: "private"},
			{name: "missing"},
		} {
			field, ok := class.Field(tc.name)
			if ok != tc.found {
				t.Errorf("Field(%q) found = %v, want %v", tc.name, ok, tc.found)
				continue
			}
			if !ok {
				if field.Name != "" {
					t.Errorf("Field(%q) answered %#v with false, want the zero Field", tc.name, field)
				}
				continue
			}
			if field.Name != tc.name {
				t.Errorf("Field(%q).Name = %q", tc.name, field.Name)
			}
			if field.Visibility != tc.visibility {
				t.Errorf("Field(%q).Visibility = %q, want %q", tc.name, field.Visibility, tc.visibility)
			}
			if field.Type != tc.hint {
				t.Errorf("Field(%q).Type = %q, want %q", tc.name, field.Type, tc.hint)
			}
		}
	})

	// The check a property write passes reads the declaration; a class whose
	// property is unset still declares it.
	t.Run("declares", func(t *testing.T) {
		declaring := &model.Class{Fields: []model.Field{{Name: "total"}}}
		if _, ok := declaring.Field("total"); !ok {
			t.Error(`Field("total") = false on a class declaring it`)
		}
		if _, ok := declaring.Field("Total"); ok {
			t.Error(`Field("Total") = true, and PHP property names are case sensitive`)
		}
		if _, ok := (&model.Class{}).Field("total"); ok {
			t.Error("a class declaring no field declares one")
		}
	})
}
