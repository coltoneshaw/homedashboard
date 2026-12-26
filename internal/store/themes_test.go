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
	registerRoundTrip("116_theme_easter", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := time.Date(2026, time.December, 26, 9, 0, 0, 0, time.UTC)
		foundationExec(ctx, t, db, `
			INSERT INTO theme_runs (theme, kind, from_days, to_days, updated_at)
			VALUES ('easter', 'easter', -7, 1, $1)`, at)
	})
	registerRoundTrip("83_theme_custom", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := time.Date(2026, time.December, 24, 9, 0, 0, 0, time.UTC)
		shades := `ARRAY['#f2f0fa','#d9d6e6','#b4b1c4','#8a8799','#4a4a5a','#1d1d27','#17171f','#121218','#0b0b10','#050508']`
		foundationExec(ctx, t, db, `
			INSERT INTO theme_custom (name, copied_from, ground, primary_shades, accent_shades, active_shades,
				banner_shades, banner_greeting, decoration, created_at, updated_at)
			VALUES ('Ours', 'christmas', '#f2f0fa', `+shades+`, `+shades+`, `+shades+`, `+shades+`, 'Hello', 'lights', $1, $1)`, at)
	})
}
