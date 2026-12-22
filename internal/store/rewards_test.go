package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00041_rewards.sql: a reward.
	registerRoundTrip("41_rewards", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO rewards (title, cost, is_on_wheel, created_at, updated_at)
			VALUES ('Round trip reward', 10, true, $1, $1)`, foundationAt)
	})
}
