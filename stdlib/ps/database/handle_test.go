package database_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/database"
)

// TestConnector covers the open function a provider takes. Open satisfies the
// function. A host builds either the default provider or an instrumented
// provider the same way.
func TestConnector(t *testing.T) {
	t.Parallel()
	var connector pkg.Connector = pkg.Open

	db, err := connector("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("connector: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	connection, err := db.Conn(t.Context())
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	t.Cleanup(func() { _ = connection.Close() })

	var one int
	if err := connection.QueryRowContext(t.Context(), "SELECT 1").Scan(&one); err != nil {
		t.Fatalf("QueryRowContext: %v", err)
	}
	if one != 1 {
		t.Errorf("SELECT 1 = %d, want 1", one)
	}
}
