package database_test

import (
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps/database"
)

// TestDatabaseOption_Apply covers writing the sizes onto a pool, plus the nil
// receiver a caller holding no option passes. A nil option leaves the pool as
// the sql package built that pool.
func TestDatabaseOption_Apply(t *testing.T) {
	t.Parallel()
	db, err := pkg.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	option := &pkg.DatabaseOption{MaxOpenConns: 4, MaxIdleConns: 2}
	option.Apply(db)
	if got := db.Stats().MaxOpenConnections; got != 4 {
		t.Errorf("MaxOpenConnections = %d, want 4", got)
	}

	var none *pkg.DatabaseOption
	none.Apply(db)
	if got := db.Stats().MaxOpenConnections; got != 4 {
		t.Errorf("a nil option rewrote MaxOpenConnections to %d, want 4", got)
	}
}
