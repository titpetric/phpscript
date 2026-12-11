package ps_test

import (
	"context"
	"database/sql"
	"testing"

	pkg "github.com/titpetric/phpscript/stdlib/ps"
)

func TestDatabaseProviderDSN(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name       string
		credential string
		driver     string
		dsn        string
	}{
		{
			name:       "sqlite relative path",
			credential: "sqlite://data/app.db",
			driver:     "sqlite",
			dsn:        "data/app.db?_busy_timeout=5000&_journal_mode=wal",
		},
		{
			name:       "sqlite relative path keeps its query",
			credential: "sqlite://data/app.db?cache=shared",
			driver:     "sqlite",
			dsn:        "data/app.db?cache=shared&_busy_timeout=5000&_journal_mode=wal",
		},
		{
			name:       "sqlite memory is left alone",
			credential: "sqlite://:memory:",
			driver:     "sqlite",
			dsn:        ":memory:",
		},
		{
			name:       "sqlite file memory is left alone",
			credential: "sqlite://file::memory:",
			driver:     "sqlite",
			dsn:        "file::memory:",
		},
		{
			name:       "sqlite mode memory is left alone",
			credential: "sqlite://file:x?mode=memory",
			driver:     "sqlite",
			dsn:        "file:x?mode=memory",
		},
		{
			name:       "sqlite file uri keeps its prefix",
			credential: "sqlite://file:data/app.db?cache=shared",
			driver:     "sqlite",
			dsn:        "file:data/app.db?cache=shared&_busy_timeout=5000&_journal_mode=wal",
		},
		{
			name:       "sqlite absolute path",
			credential: "sqlite:///srv/app.db",
			driver:     "sqlite",
			dsn:        "/srv/app.db?_busy_timeout=5000&_journal_mode=wal",
		},
		{
			name:       "mysql gets its options",
			credential: "mysql://user:pass@tcp(host:3306)/app",
			driver:     "mysql",
			dsn:        "user:pass@tcp(host:3306)/app?collation=utf8mb4_general_ci&parseTime=true&loc=Local",
		},
		{
			name:       "postgres maps to pgx",
			credential: "postgres://app",
			driver:     "pgx",
			dsn:        "postgres://app",
		},
		{
			name:       "unknown driver is left alone",
			credential: "oracle://app",
			driver:     "oracle",
			dsn:        "app",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var gotDriver, gotDSN string
			provider := pkg.NewDatabaseProvider(func(driver, dsn string) (*pkg.DB, error) {
				gotDriver, gotDSN = driver, dsn
				return sql.Open("sqlite", ":memory:")
			})
			provider.Register("db", test.credential)

			db, err := provider.Open(context.Background(), "db")
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			t.Cleanup(func() { _ = db.Close() })

			if gotDriver != test.driver {
				t.Errorf("driver = %q, want %q", gotDriver, test.driver)
			}
			if gotDSN != test.dsn {
				t.Errorf("dsn = %q, want %q", gotDSN, test.dsn)
			}
		})
	}
}
