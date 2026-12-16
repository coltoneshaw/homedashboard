package money

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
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

// ListLines is listLines, for the tests.
func ListLines(ctx context.Context, q store.Querier, parent string) ([]Transaction, error) {
	return listLines(ctx, q, parent)
}

// SaveCategory is saveCategory at the store's own time, for the tests.
func SaveCategory(ctx context.Context, db *store.DB, c *Category) error {
	_, err := saveCategory(ctx, db, c, db.Now())
	return err
}
