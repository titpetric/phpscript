package tests_test

import (
	"reflect"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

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
