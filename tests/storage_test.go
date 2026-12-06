package tests_test

import (
	"reflect"
	"testing"

	harness "github.com/titpetric/phpscript/tests"
)

// TestRecord covers the struct a Get answers with. Record exports both fields,
// and runner.helperGet reads `$rec->key` by reflection on those fields; an
// unexported field would be invisible to a script.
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
