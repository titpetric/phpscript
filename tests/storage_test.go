package tests_test

import (
	"reflect"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

func TestNewFailStorage(t *testing.T) {
	storage, err := harness.NewFailStorage(t.Context())
	if err == nil {
		t.Fatal("NewFailStorage returned no error")
	}
	if storage != nil {
		t.Errorf("NewFailStorage returned %v, want nil", storage)
	}
	if got, want := err.Error(), "boom"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestRecord(t *testing.T) {
	record := harness.Record{Key: "color", Value: "blue"}
	if record.Key != "color" || record.Value != "blue" {
		t.Errorf("Record = %+v, want {color blue}", record)
	}

	for _, name := range []string{"Key", "Value"} {
		field, ok := reflect.TypeOf(record).FieldByName(name)
		if !ok {
			t.Fatalf("Record declares no field %s", name)
		}
		if !field.IsExported() {
			t.Errorf("Record.%s is unexported, so a script cannot read it", name)
		}
	}
}
