package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestAReadOnlyContextRefusesEveryWriteAndOnlyWrites holds the guard a route
// marked kit.Reads runs under: reads go through, and every way to write is
// refused before a statement is sent.
func TestAReadOnlyContextRefusesEveryWriteAndOnlyWrites(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	one := func(r store.Row) (int, error) { return store.Value[int](r) }
	const noRow = `FROM people WHERE false`

	for _, tc := range []struct {
		name  string
		do    func(ctx context.Context) error
		write bool
	}{
		{"a select", func(c context.Context) error { _, err := store.QueryOne(c, db, "one", one, `SELECT 1`); return err }, false},
		{"a select of many", func(c context.Context) error {
			_, err := store.QueryAll(c, db, "many", one, `SELECT 1 `+noRow)
			return err
		}, false},
		{"a with that reads", func(c context.Context) error {
			_, err := store.QueryOne(c, db, "with", one, `WITH one AS (SELECT 1 AS n) SELECT n FROM one`)
			return err
		}, false},
		{"a column that says updated", func(c context.Context) error {
			_, err := store.QueryAll(c, db, "col", one, `SELECT 1 AS updated_at `+noRow)
			return err
		}, false},
		{"an exec", func(c context.Context) error {
			return store.Exec(c, db, "x", `UPDATE people SET name = name WHERE false`)
		}, true},
		{"an exec of one", func(c context.Context) error {
			return store.ExecOne(c, db, "x", `UPDATE people SET name = name WHERE false`)
		}, true},
		{"an insert that returns", func(c context.Context) error {
			_, err := store.QueryOne(c, db, "ins", one, `INSERT INTO people (id) SELECT 1 WHERE false RETURNING 1`)
			return err
		}, true},
		{"a with that deletes", func(c context.Context) error {
			_, err := store.QueryAll(c, db, "del", one, `WITH gone AS (DELETE FROM people WHERE false RETURNING 1) SELECT 1 FROM gone`)
			return err
		}, true},
		{"a transaction", func(c context.Context) error { return db.InTx(c, func(store.Tx) error { return nil }) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.do(store.ReadOnly(t.Context()))
			if got := errors.Is(err, store.ErrReadOnly); got != tc.write {
				t.Errorf("read-only: refused %v (%v), want %v", got, err, tc.write)
			}
			// Without the mark nothing is refused for being a write.
			if err := tc.do(t.Context()); errors.Is(err, store.ErrReadOnly) {
				t.Errorf("refused with no mark: %v", err)
			}
		})
	}
}
