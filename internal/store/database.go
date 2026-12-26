package store

import (
	"context"
	"fmt"
)

// DatabaseName returns the name of the database this pool is connected to,
// as the server itself reports it, never as parsed from the connection URL.
func (db *DB) DatabaseName(ctx context.Context) (string, error) {
	return QueryOne(ctx, db, "read the database name", Value[string], `SELECT current_database()`)
}

// PeopleCountAnySchema is PeopleCount on a database that may not be migrated
// yet: with no people table it answers 0 rather than failing.
func (db *DB) PeopleCountAnySchema(ctx context.Context) (int, error) {
	exists, err := QueryOne(ctx, db, "look for the people table", Value[bool], `SELECT to_regclass('people') IS NOT NULL`)
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, nil
	}
	n, err := db.PeopleCount(ctx)
	if err != nil {
		return 0, fmt.Errorf("store: %w", err)
	}
	return n, nil
}
