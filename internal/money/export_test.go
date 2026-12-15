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
