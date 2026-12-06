package database_test

import (
	"context"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/titpetric/phpscript/internal/testutil"
	"github.com/titpetric/phpscript/runner"
	pkg "github.com/titpetric/phpscript/stdlib/ps/database"
)

// newLiveMigrate returns a migration handle for an in-memory sqlite and the
// given script filesystem, plus the pool it runs on. It resolves through a
// provider and the registered constructor, the path a script takes.
func newLiveMigrate(t *testing.T, root fs.FS) (*pkg.DatabaseMigrate, *pkg.DB) {
	t.Helper()

	provider := pkg.NewDatabaseProvider(pkg.Open)
	provider.Register("shop", "sqlite://:memory:")
	rt := testutil.Runtime(t, io.Discard, runner.Options{Database: provider, RootFS: root})
	pkg.RegisterMigrate(rt)
	t.Cleanup(func() {
		if pool, err := provider.Open(context.Background(), "shop"); err == nil {
			_ = pool.Close()
		}
	})

	ctor, ok := rt.LookupConstructor("Database\\Migrate")
	if !ok {
		t.Fatal("new Database\\Migrate resolves to nothing")
	}
	build, ok := ctor.(func(context.Context, ...string) (*pkg.DatabaseMigrate, error))
	if !ok {
		t.Fatalf("the registered constructor is %T", ctor)
	}
	migrations, err := build(t.Context(), "shop")
	if err != nil {
		t.Fatalf("new Database\\Migrate(shop): %v", err)
	}
	pool, err := provider.Open(t.Context(), "shop")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return migrations, pool
}

// TestDatabaseMigrate covers the handle a script holds on a schema: the
// connection it runs the SQL on, the filesystem it reads the files from, plus
// the project mig records applied files under. Running the same set twice
// applies each file once: mig reads its record to decide; a deployment
// that migrates on every process start does not replay the schema.
func TestDatabaseMigrate(t *testing.T) {
	t.Parallel()
	migrations, pool := newLiveMigrate(t, fstest.MapFS{
		"schema/0001-users.up.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE users (id INTEGER PRIMARY KEY);"),
		},
	})
	if err := migrations.Load("schema/*.up.sql"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, pass := range []string{"first", "second"} {
		if err := migrations.Run(t.Context()); err != nil {
			t.Fatalf("Run, %s pass: %v", pass, err)
		}
	}

	var project string
	if err := pool.QueryRowContext(t.Context(),
		"SELECT DISTINCT project FROM migrations").Scan(&project); err != nil {
		t.Fatalf("reading the migration record: %v", err)
	}
	if project != "shop" {
		t.Errorf("recorded project = %q, want the connection name %q", project, "shop")
	}
}

// TestDatabaseMigrate_Run covers applying a schema, and the empty set. Every
// statement of every matched file runs against the connection and the tables
// are there when Run returns. A pattern matching nothing returns nil: a script
// can hold a schema directory it has not filled yet. The binding has
// always let such a script start.
func TestDatabaseMigrate_Run(t *testing.T) {
	t.Parallel()
	root := fstest.MapFS{
		"schema/0001-users.up.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE users (id INTEGER PRIMARY KEY);\nCREATE TABLE sessions (id TEXT);"),
		},
	}

	migrations, pool := newLiveMigrate(t, root)
	if err := migrations.Load("schema/*.up.sql"); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := migrations.Run(t.Context()); err != nil {
		t.Fatalf("Run: %v", err)
	}

	rows, err := pool.QueryContext(t.Context(),
		"SELECT name FROM sqlite_master WHERE type = 'table' AND name IN ('users', 'sessions') ORDER BY name")
	if err != nil {
		t.Fatalf("reading the schema back: %v", err)
	}
	defer rows.Close()
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scanning a table name: %v", err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("reading the schema back: %v", err)
	}
	if len(tables) != 2 || tables[0] != "sessions" || tables[1] != "users" {
		t.Errorf("tables = %v, want sessions and users", tables)
	}

	empty, _ := newLiveMigrate(t, root)
	if err := empty.Load("unwritten/*.up.sql"); err != nil {
		t.Fatalf("Load over an empty directory: %v", err)
	}
	if err := empty.Run(t.Context()); err != nil {
		t.Errorf("Run over an empty set = %v, want nil", err)
	}
}
