package database_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps/database"
)

// TestOpen covers the pool DatabaseProvider builds by default. sql.Open
// records the driver and the DSN and connects to nothing. A pool exists before
// any server has answered, and a provider holding ten connection strings opens
// no sockets at startup. The pdo client detects the driver from the pool and
// rebinds placeholders for the dialect.
func TestOpen(t *testing.T) {
	t.Parallel()
	db, err := pkg.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if got := db.Stats().OpenConnections; got != 0 {
		t.Errorf("OpenConnections = %d before the first statement, want 0", got)
	}

	// The pool is usable: the first statement is what dials.
	if err := db.PingContext(t.Context()); err != nil {
		t.Fatalf("PingContext: %v", err)
	}
	if got := db.Stats().OpenConnections; got != 1 {
		t.Errorf("OpenConnections = %d after a ping, want 1", got)
	}
}

// newLiveDatabase returns a client over an in-memory sqlite holding a users
// table with two rows. It resolves through a provider, the path a host takes.
func newLiveDatabase(t *testing.T) *pkg.Database {
	t.Helper()

	provider := pkg.NewDatabaseProvider(pkg.Open)
	provider.Register("test", "sqlite://:memory:")
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: provider})

	db, err := pkg.Connect(rt, t.Context(), "test")
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(func() {
		if pool, err := provider.Open(context.Background(), "test"); err == nil {
			_ = pool.Close()
		}
	})

	for _, statement := range []string{
		"CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)",
		"INSERT INTO users (id, name) VALUES (1, 'Ada'), (2, 'Grace')",
	} {
		if _, err := db.Query(t.Context(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	return db
}
