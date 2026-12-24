package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	registerRoundTrip("100_example_plants", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO example_plants (name, watered_at) VALUES ('Fern', $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO example_waterings (plant, day) VALUES ('Fern', '2026-01-02')`)
	})
}
