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

// RowsForTest runs a query whose columns are all text and returns its rows.
// It exists for the schema test, which reads Postgres's own catalogue.
func (db *DB) RowsForTest(ctx context.Context, sql string, args ...any) ([][]string, error) {
	rows, err := db.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("store: rows for test: %w", err)
	}
	defer rows.Close()
	var out [][]string
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("store: rows for test: %w", err)
		}
		row := make([]string, len(values))
		for i, v := range values {
			row[i], _ = v.(string)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
