package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00047_idle_immich.sql: the album the Immich sync kept and one photo.
	registerRoundTrip("47_idle_immich", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO idle_immich_albums (id, found, album_id, name, synced_at)
			VALUES (1, TRUE, '5a1d3c0e-0000-4000-8000-00000000d0a1', 'Dashboard', $1)`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO idle_immich_photos (asset_id, sort_order, width, height, color, version)
			VALUES ('a55e7000-0000-4000-8000-000000000001', 0, 2400, 1500, '#777777', 'checksum')`)
	})
}
