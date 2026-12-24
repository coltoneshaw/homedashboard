package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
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
// It exists for the schema test, which reads Postgres's own catalog.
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

// PersonUpdate is PersonUpdateTx in its own transaction, for the tests.
func (db *DB) PersonUpdate(ctx context.Context, id int64, p PersonParams) (Person, error) {
	var out Person
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		out, err = db.PersonUpdateTx(ctx, tx, id, p)
		return err
	})
	return out, err
}

// PersonSetPinHash is PersonSetPinHashTx in its own transaction, for the tests.
func (db *DB) PersonSetPinHash(ctx context.Context, id int64, hash *string) error {
	return db.InTx(ctx, func(tx Tx) error { return db.PersonSetPinHashTx(ctx, tx, id, hash) })
}

// PinSessionEndForPerson is PinSessionEndForPersonTx in its own transaction,
// for the tests.
func (db *DB) PinSessionEndForPerson(ctx context.Context, personID int64) error {
	return db.InTx(ctx, func(tx Tx) error { return db.PinSessionEndForPersonTx(ctx, tx, personID) })
}

// PinThrottleClear is PinThrottleClearTx in its own transaction, for the tests.
func (db *DB) PinThrottleClear(ctx context.Context) error {
	return db.InTx(ctx, func(tx Tx) error { return db.PinThrottleClearTx(ctx, tx) })
}

// MapDriverError runs pgErr on what the driver could answer: a Postgres
// error with the given SQLSTATE (when code is not empty), or a plain one.
func MapDriverError(ctx context.Context, code string, plain error) error {
	if code == "" {
		return pgErr(ctx, plain)
	}
	return pgErr(ctx, &pgconn.PgError{Code: code, Message: "canceling statement due to user request"})
}
