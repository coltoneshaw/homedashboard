package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// querier is what runs SQL: the pool, or a transaction in progress. The four
// helpers below take one, so a query reads the same in or out of a
// transaction (db.pool, or tx.tx inside a method whose name ends in Tx).
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// The four shapes nearly every query has. Each takes what it is doing, in
// the words the error will carry ("get person 4"), and returns its error
// already mapped by pgErr and wrapped as "store: what: ...", so a method that
// uses one has no error handling of its own to get wrong. docs/sql.md is the
// whole scheme.

// queryOne reads a single row with a table's scan function. ErrNotFound when
// there is none: a get by id, or an INSERT or UPDATE with RETURNING.
func queryOne[T any](
	ctx context.Context, q querier, what string, scan func(pgx.Row) (T, error), sql string, args ...any,
) (T, error) {
	v, err := scan(q.QueryRow(ctx, sql, args...))
	if err != nil {
		var zero T
		return zero, fmt.Errorf("store: %s: %w", what, pgErr(err))
	}
	return v, nil
}

// queryAll reads every row with a table's scan function. No rows is an empty
// list, never nil and never an error.
func queryAll[T any](
	ctx context.Context, q querier, what string, scan func(pgx.Row) (T, error), sql string, args ...any,
) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", what, pgErr(err))
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (T, error) { return scan(row) })
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", what, pgErr(err))
	}
	return out, nil
}

// scanValue is the scan function for a query that selects one column: a
// count, a sum, a balance.
func scanValue[T any](row pgx.Row) (T, error) {
	var v T
	err := row.Scan(&v)
	return v, err
}

// execOne runs a write that must find its row. ErrNotFound when it matched
// none: an UPDATE or DELETE by id.
func execOne(ctx context.Context, q querier, what, sql string, args ...any) error {
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("store: %s: %w", what, pgErr(err))
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: %s: %w", what, ErrNotFound)
	}
	return nil
}

// exec runs a write that may match any number of rows, none included: an
// upsert, or ending whatever sessions happen to be open.
func exec(ctx context.Context, q querier, what, sql string, args ...any) error {
	_, err := execCount(ctx, q, what, sql, args...)
	return err
}

// execCount is exec for a caller that wants to know how many rows it was.
func execCount(ctx context.Context, q querier, what, sql string, args ...any) (int, error) {
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		return 0, fmt.Errorf("store: %s: %w", what, pgErr(err))
	}
	return int(tag.RowsAffected()), nil
}
