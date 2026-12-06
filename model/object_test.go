package model_test

import (
	"reflect"
	"testing"

	"github.com/titpetric/phpscript/model"
)

// TestObject covers constructing an instance and reading a property back.
// NewObject takes the class and leaves Props unallocated; the first SetProp
// builds the map.
func TestObject(t *testing.T) {
	t.Parallel()
	t.Run("construct", func(t *testing.T) {
		class := &model.Class{Name: "Invoice", Fields: []model.Field{{Name: "total"}}}
		obj := model.NewObject(class)

		if obj.Class != class {
			t.Error("NewObject lost the class it was handed")
		}
		if obj.Len() != 0 {
			t.Errorf("a fresh object has %d properties, want 0", obj.Len())
		}
		if _, ok := obj.Prop("total"); ok {
			t.Error(`Prop("total") answered true on a declared property nothing has set`)
		}

		obj.SetProp("total", int64(42))
		value, ok := obj.Prop("total")
		if !ok {
			t.Fatal(`Prop("total") = false after SetProp`)
		}
		if value != int64(42) {
			t.Errorf(`Prop("total") = %v, want 42`, value)
		}
		if obj.Len() != 1 {
			t.Errorf("Len() = %d after one SetProp, want 1", obj.Len())
		}
	})

	// The name a constructed object records. The runtime writes the receiving
	// variable there. A value printed back names its assignment site.
	t.Run("set id", func(t *testing.T) {
		obj := model.NewObject(nil)
		if obj.ID != "" {
			t.Errorf("a fresh object carries the ID %q", obj.ID)
		}

		obj.SetID("invoice")
		if obj.ID != "invoice" {
			t.Errorf("ID = %q after SetID, want \"invoice\"", obj.ID)
		}

		obj.SetID("other")
		if obj.ID != "other" {
			t.Errorf("ID = %q after a second SetID, want \"other\"", obj.ID)
		}
	})

	// The order PHP reads properties back in: the declared fields in declaration
	// order, then the fields the script added, in the order added. json_encode,
	// print_r, the (array) cast and foreach all read this.
	//
	// A property written straight into Props bypasses the record and sorts after
	// the rest. A missed SetProp degrades to a stable order, the same on every run.
	t.Run("names", func(t *testing.T) {
		class := &model.Class{Fields: []model.Field{{Name: "total"}, {Name: "currency"}}}
		obj := model.NewObject(class)

		obj.SetProp("dynamic", 1)
		obj.SetProp("currency", "EUR")
		obj.SetProp("total", int64(42))

		if got, want := obj.Names(), []string{"total", "currency", "dynamic"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Names() = %v, want %v", got, want)
		}

		obj.Props["unrecorded"] = true
		if got, want := obj.Names(), []string{"total", "currency", "dynamic", "unrecorded"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Names() = %v with a direct Props write, want %v", got, want)
		}
	})

	// unset on a property. A declared field assigned again lands back in its
	// declared position. SetProp appends a dynamic field, and the order survives
	// the round trip as PHP's does.
	t.Run("delete prop", func(t *testing.T) {
		class := &model.Class{Fields: []model.Field{{Name: "total"}}}
		obj := model.NewObject(class)
		obj.SetProp("total", int64(1))
		obj.SetProp("note", "first")

		obj.DeleteProp("total")
		if _, ok := obj.Prop("total"); ok {
			t.Error("the property is still readable after DeleteProp")
		}
		if got, want := obj.Names(), []string{"note"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Names() = %v after DeleteProp, want %v", got, want)
		}

		obj.SetProp("total", int64(2))
		if got, want := obj.Names(), []string{"total", "note"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Names() = %v after reassigning a declared field, want %v", got, want)
		}

		before := obj.Len()
		obj.DeleteProp("absent")
		if obj.Len() != before {
			t.Errorf("DeleteProp on an absent name changed Len() from %d to %d", before, obj.Len())
		}
	})

	// Walking properties in Names order and stopping on false.
	t.Run("range", func(t *testing.T) {
		obj := model.NewObject(&model.Class{Fields: []model.Field{{Name: "a"}, {Name: "b"}, {Name: "c"}}})
		obj.SetProp("a", 1)
		obj.SetProp("b", 2)
		obj.SetProp("c", 3)

		var seen []string
		obj.Range(func(name string, _ any) bool {
			seen = append(seen, name)
			return true
		})
		if got, want := seen, []string{"a", "b", "c"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Range visited %v, want %v", got, want)
		}

		seen = nil
		obj.Range(func(name string, _ any) bool {
			seen = append(seen, name)
			return name != "b"
		})
		if got, want := seen, []string{"a", "b"}; !reflect.DeepEqual(got, want) {
			t.Errorf("Range visited %v after fn answered false, want %v", got, want)
		}
	})
}
