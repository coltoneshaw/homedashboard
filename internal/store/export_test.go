package store

import (
	"context"
	"fmt"
)

// ExecForTest runs one statement straight against the pool. It exists for the
// round-trip seeders in store_test, which put rows in tables before any store
// method for them is written; being in a _test.go file, it is not part of the
// package anyone else can call.
func (db *DB) ExecForTest(ctx context.Context, sql string, args ...any) error {
	if _, err := db.pool.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("store: exec for test: %w", err)
	}
	return nil
}
