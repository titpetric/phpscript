package ps_test

import (
	"reflect"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func TestBridge(t *testing.T) {
	t.Parallel()
	typ := reflect.TypeOf((*pkg.Bridge)(nil))
	for _, method := range []string{
		"Begin", "Close", "Commit", "Connect", "Get", "GetAll", "Insert",
		"InsertID", "Query", "Replace", "Rollback", "RowsAffected", "Update", "WithObserver",
	} {
		if _, ok := typ.MethodByName(method); !ok {
			t.Errorf("Bridge has no %s method", method)
		}
	}
}

func TestQueryLogEntry(t *testing.T) {
	t.Parallel()
	entry := pkg.QueryLogEntry{Query: "select 1", Args: []any{1}, TxDepth: 2}
	if entry.Query != "select 1" || entry.TxDepth != 2 || !reflect.DeepEqual(entry.Args, []any{1}) {
		t.Errorf("entry = %+v, want the fields it was built with", entry)
	}
}
