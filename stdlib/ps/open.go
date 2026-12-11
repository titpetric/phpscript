package ps

import (
	"database/sql"
	"fmt"
)

// Open returns a *DB from a driver name and a DSN.
func Open(driver, dsn string) (*DB, error) {
	pool, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	return newDB(pool, driver), nil
}
