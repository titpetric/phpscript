package ps_test

import (
	"context"
	"io"
	"testing"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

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

	if err := db.PingContext(t.Context()); err != nil {
		t.Fatalf("PingContext: %v", err)
	}
	if got := db.Stats().OpenConnections; got != 1 {
		t.Errorf("OpenConnections = %d after a ping, want 1", got)
	}
}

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
