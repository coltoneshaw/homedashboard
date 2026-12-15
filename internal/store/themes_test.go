package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	registerRoundTrip("07_themes", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)
		foundationExec(ctx, t, db, `
			INSERT INTO theme_runs (theme, from_month, from_day, to_month, to_day, updated_at)
			VALUES ('christmas', 12, 1, 1, 1, $1)`, at)
		foundationExec(ctx, t, db, `INSERT INTO theme_shown (is_only, theme, updated_at) VALUES (TRUE, 'christmas', $1)`, at)
	})
}
