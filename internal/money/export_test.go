package money

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Category is a kept category, for the tests.
type Category = category

// ListCategories is listCategories, for the tests.
func ListCategories(ctx context.Context, q store.Querier, month dates.Date) ([]Category, error) {
	return listCategories(ctx, q, month)
}

// Transaction is a kept transaction or line, for the tests.
type Transaction = transaction

// ListTransactions is listTransactions, for the tests.
func ListTransactions(ctx context.Context, q store.Querier) ([]Transaction, error) {
	return listTransactions(ctx, q, 100)
}

// ListLines returns the lines of one transaction, for the tests.
func ListLines(ctx context.Context, q store.Querier, parent string) ([]Transaction, error) {
	return store.QueryAll(ctx, q, "list money transaction lines", scanTransaction, `
		SELECT `+transactionColumns+` FROM money_transactions WHERE parent_ref = $1 ORDER BY id`, parent)
}

// SaveCategory is saveCategory at the store's own time, for the tests.
func SaveCategory(ctx context.Context, db *store.DB, c *Category) error {
	_, err := saveCategory(ctx, db, c, db.Now())
	return err
}

// Account is a kept account, for the tests.
type Account = account

// SaveAccount is saveAccount at the store's own time, for the tests.
func SaveAccount(ctx context.Context, db *store.DB, a *Account) error {
	return saveAccount(ctx, db, a, db.Now())
}

// SaveTransaction is saveTransaction at the store's own time, for the tests.
func SaveTransaction(ctx context.Context, db *store.DB, t *Transaction) error {
	return saveTransaction(ctx, db, t, db.Now())
}

// Scheduled is a kept scheduled transaction or line, for the tests.
type Scheduled = scheduled

// SaveScheduled is saveScheduled at the store's own time, for the tests.
func SaveScheduled(ctx context.Context, db *store.DB, s *Scheduled) error {
	return saveScheduled(ctx, db, s, db.Now())
}

// SaveRead records that a kind was read from an app's budget, for the tests.
func SaveRead(ctx context.Context, db *store.DB, kind, app, budget string) error {
	return saveRead(ctx, db, kind, read{App: app, Budget: budget, Cursor: "1"}, db.Now())
}

// Used is used, for the tests.
func Used(spent, balance int64) (int, bool) { return used(spent, balance) }

// SaveWholeRead records that a kind was read whole from an app's budget, for
// the tests.
func SaveWholeRead(ctx context.Context, db *store.DB, kind, app, budget string) error {
	at := db.Now()
	return saveRead(ctx, db, kind, read{App: app, Budget: budget, Cursor: "1", FilledAt: &at}, at)
}

// DeleteTransactions is deleteTransactions, for the tests.
func DeleteTransactions(ctx context.Context, q store.Querier, refs ...string) error {
	_, err := deleteTransactions(ctx, q, refs)
	return err
}

// SaveIncome records what came in in a month, at the store's own time, for
// the tests.
func SaveIncome(ctx context.Context, db *store.DB, month dates.Date, milli int64) error {
	return saveIncome(ctx, db, income{Month: month, IncomeMilli: milli}, db.Now())
}

// IncomeOf is what is kept as having come in in a month, false when
// nothing is, for the tests.
func IncomeOf(ctx context.Context, db *store.DB, month dates.Date) (int64, bool, error) {
	rows, err := listIncome(ctx, db, month)
	if err != nil || len(rows) == 0 || rows[0].Month != month {
		return 0, false, err
	}
	return rows[0].IncomeMilli, true, nil
}

// OutOfIn is outOfIn, for the tests.
func OutOfIn(in, out int64) (int, bool) { return outOfIn(in, out) }

// PerDay is perDay, for the tests: the cents a day left, by the cents spent
// and the limit.
func PerDay(spent, limit int64, day, days int) *int64 {
	return perDay(&wire.MoneyGroup{Amounts: &wire.MoneySpend{SpentCents: spent, LimitCents: limit}}, day, days)
}

// PerDayNone is perDay for a reader sent no amounts, for the tests.
func PerDayNone() *int64 {
	return perDay(&wire.MoneyGroup{}, 1, 30)
}
