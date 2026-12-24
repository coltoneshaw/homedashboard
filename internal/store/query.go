package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// This file is how SQL is run, by this package for the platform's tables
// and by each module for its own. A module keeps its queries in its own
// package and reaches the database only through the helpers here: it never
// sees the pool, the driver, or a Postgres error. docs/sql.md is the scheme.

// Querier is what a query runs against: the *DB, or a Tx inside InTx. A
// function that takes one works the same in or out of a transaction.
//
// Only this package can make one: there is no way to run SQL except through
// the helpers below.
type Querier interface {
	conn() conn
}

// conn is the pool or a transaction, as pgx has them.
type conn interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (db *DB) conn() conn { return db.pool }

func (tx Tx) conn() conn { return tx.tx }

// Row is one row of an answer, for a table's scan function to read:
//
//	func scanChore(row store.Row) (Chore, error) {
//		var c Chore
//		err := row.Scan(&c.ID, &c.Name, &c.Stars)
//		return c, err
//	}
type Row interface {
	Scan(dest ...any) error
}

// Now is the instant a write binds. Postgres never supplies the time: no SQL
// says now() or CURRENT_DATE (a test reads the source to make sure), so a
// stopped clock and the stored rows agree. It is the same clock every
// service was built with.
func (db *DB) Now() time.Time { return db.clk.Now() }

// The four shapes nearly every query has. Each takes what it is doing, in
// the words the error will carry ("get chore 4"), and returns its error
// already mapped to ErrNotFound, ErrConflict or ErrReferenced and wrapped as
// "store: what: ...". A function that uses one has no error handling of its
// own to get wrong.

// ErrReadOnly is what a helper returns when the request it runs for may only
// read (ReadOnly) and the statement is a write. It is a bug in the route, not
// something a reader caused, so Fail answers it as a 500.
var ErrReadOnly = errors.New("store: this request may only read")

type readOnlyKey struct{}

// ReadOnly returns a context whose store helpers refuse to write: Exec,
// ExecOne, ExecCount, InTx and a query that is not a plain read. The platform
// runs a handler marked kit.Reads with it, so a route that is not audited
// for its changes cannot make one.
func ReadOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, readOnlyKey{}, true)
}

func mayOnlyRead(ctx context.Context) bool {
	only, _ := ctx.Value(readOnlyKey{}).(bool)
	return only
}

// writes says whether a statement could change a row: it is not a SELECT or
// a WITH, or it names INSERT, UPDATE, DELETE, MERGE or TRUNCATE as a word.
func writes(sql string) bool {
	words := strings.FieldsFunc(strings.ToUpper(sql), func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if len(words) == 0 || words[0] != "SELECT" && words[0] != "WITH" {
		return true
	}
	return slices.ContainsFunc(words, func(w string) bool {
		return slices.Contains([]string{"INSERT", "UPDATE", "DELETE", "MERGE", "TRUNCATE"}, w)
	})
}

// QueryOne reads a single row with a table's scan function. ErrNotFound when
// there is none: a get by id, or an INSERT or UPDATE with RETURNING.
func QueryOne[T any](
	ctx context.Context, q Querier, what string, scan func(Row) (T, error), sql string, args ...any,
) (T, error) {
	if mayOnlyRead(ctx) && writes(sql) {
		var zero T
		return zero, fmt.Errorf("store: %s: %w", what, ErrReadOnly)
	}
	v, err := scan(q.conn().QueryRow(ctx, sql, args...))
	if err != nil {
		var zero T
		return zero, fmt.Errorf("store: %s: %w", what, pgErr(ctx, err))
	}
	return v, nil
}

// QueryAll reads every row with a table's scan function. No rows is an empty
// list, never nil and never an error.
func QueryAll[T any](
	ctx context.Context, q Querier, what string, scan func(Row) (T, error), sql string, args ...any,
) ([]T, error) {
	if mayOnlyRead(ctx) && writes(sql) {
		return nil, fmt.Errorf("store: %s: %w", what, ErrReadOnly)
	}
	rows, err := q.conn().Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", what, pgErr(ctx, err))
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (T, error) { return scan(row) })
	if err != nil {
		return nil, fmt.Errorf("store: %s: %w", what, pgErr(ctx, err))
	}
	return out, nil
}

// Value is the scan function for a query that selects one column: a count, a
// sum, a balance. Use it as Value[int].
func Value[T any](row Row) (T, error) {
	var v T
	err := row.Scan(&v)
	return v, err
}

// ExecOne runs a write that must find its row. ErrNotFound when it matched
// none: an UPDATE or DELETE by id.
func ExecOne(ctx context.Context, q Querier, what, sql string, args ...any) error {
	n, err := ExecCount(ctx, q, what, sql, args...)
	if err == nil && n == 0 {
		return fmt.Errorf("store: %s: %w", what, ErrNotFound)
	}
	return err
}

// Exec runs a write that may match any number of rows, none included: an
// upsert, or ending whatever sessions happen to be open.
func Exec(ctx context.Context, q Querier, what, sql string, args ...any) error {
	_, err := ExecCount(ctx, q, what, sql, args...)
	return err
}

// ExecCount is Exec for a caller that wants to know how many rows it was.
func ExecCount(ctx context.Context, q Querier, what, sql string, args ...any) (int, error) {
	if mayOnlyRead(ctx) {
		return 0, fmt.Errorf("store: %s: %w", what, ErrReadOnly)
	}
	tag, err := q.conn().Exec(ctx, sql, args...)
	if err != nil {
		return 0, fmt.Errorf("store: %s: %w", what, pgErr(ctx, err))
	}
	return int(tag.RowsAffected()), nil
}
