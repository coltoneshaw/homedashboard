package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00042_rewards.sql: a reward.
	registerRoundTrip("42_rewards", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO rewards (title, cost, is_on_wheel, created_at, updated_at)
			VALUES ('Round trip reward', 10, true, $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO star_ledger (kind, amount, source, created_at)
			VALUES ('spend', -10, 'redeem', $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO reward_redemptions (kind, reward_id, cost, star_entry_id, created_at)
			SELECT 'buy', r.id, 10, l.id, $1 FROM rewards r, star_ledger l
			WHERE r.title = 'Round trip reward' AND l.kind = 'spend'`, foundationAt)
	})
}
