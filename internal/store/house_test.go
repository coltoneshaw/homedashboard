package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("89_house", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO house_devices (entity_key, kind, name, room_key, room_name, is_on, needs_pin, updated_at)
			VALUES ('light.round_trip', 'light', 'Round trip', 'kitchen', 'Kitchen', TRUE, FALSE, $1)`, foundationAt)
		foundationExec(ctx, t, db, `UPDATE house_hub SET changes = 3, synced_at = $1`, foundationAt)
	})
	registerRoundTrip("141_house_vacuum_rooms", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO house_devices (entity_key, kind, name, is_on, needs_pin, state, can_clean_rooms, asked_rooms, updated_at)
			VALUES ('vacuum.round_trip', 'vacuum', 'Robot vacuum', TRUE, FALSE, 'cleaning', TRUE, ARRAY['Kitchen'], $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO house_areas (area_key, name, updated_at) VALUES ('kitchen', 'Kitchen', $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO house_vacuum_rooms (vacuum_key, area_key) VALUES ('vacuum.round_trip', 'kitchen')`)
	})
	registerRoundTrip("143_house_vacuum_map", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO house_devices (entity_key, kind, name, is_on, needs_pin, state, map_camera, updated_at)
			VALUES ('vacuum.map_round_trip', 'vacuum', 'Robot vacuum', FALSE, FALSE, 'docked', 'camera.vacuum_map', $1)`, foundationAt)
	})
}

func TestHouseSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	const insert = `INSERT INTO house_devices (entity_key, kind, name, room_key, room_name, is_on, level, inside, needs_pin, updated_at)
		VALUES ($1, $2, $3, $4, $5, FALSE, $6, $7, FALSE, $8)`
	for _, tc := range []struct {
		name string
		args []any
	}{
		{"a kind nobody draws", []any{"fan.attic", "fan", "Attic", nil, nil, nil, nil, foundationAt}},
		{"a light with no room", []any{"light.a", "light", "Lamp", nil, nil, nil, nil, foundationAt}},
		{"a scene with a room", []any{"scene.a", "scene", "Movie", "kitchen", "Kitchen", nil, nil, foundationAt}},
		{"a room key with a capital", []any{"light.b", "light", "Lamp", "Kitchen", "Kitchen", nil, nil, foundationAt}},
		{"a room name with no key", []any{"light.c", "light", "Lamp", "kitchen", nil, nil, nil, foundationAt}},
		{"a speaker with no volume", []any{"media_player.a", "speaker", "Kitchen", "kitchen", "Kitchen", nil, nil, foundationAt}},
		{"a climate with no inside", []any{"climate.a", "climate", "Heat", nil, nil, 70, nil, foundationAt}},
		{"a volume over a thousand", []any{"media_player.b", "speaker", "Kitchen", "kitchen", "Kitchen", 1001, nil, foundationAt}},
		{"a name of no letters", []any{"light.d", "light", "", "kitchen", "Kitchen", nil, nil, foundationAt}},
		{"a climate with no range", []any{"climate.b", "climate", "Heat", nil, nil, 70, 68, foundationAt}},
		{"an entity key too short", []any{"l", "light", "Lamp", "kitchen", "Kitchen", nil, nil, foundationAt}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := db.ExecForTest(ctx, insert, tc.args...); err == nil {
				t.Fatal("the schema should have refused this")
			}
		})
	}
	t.Run("a range that runs backwards", func(t *testing.T) {
		if err := db.ExecForTest(ctx, `INSERT INTO house_devices (entity_key, kind, name, is_on, level, inside, range_low, range_high, needs_pin, updated_at)
			VALUES ('climate.c', 'climate', 'Heat', FALSE, 70, 68, 90, 50, TRUE, $1)`, foundationAt); err == nil {
			t.Fatal("the schema should have refused this")
		}
	})
	t.Run("a range on a light", func(t *testing.T) {
		if err := db.ExecForTest(ctx, `INSERT INTO house_devices (entity_key, kind, name, room_key, room_name, is_on, range_low, range_high, needs_pin, updated_at)
			VALUES ('light.r', 'light', 'Lamp', 'kitchen', 'Kitchen', FALSE, 50, 90, FALSE, $1)`, foundationAt); err == nil {
			t.Fatal("the schema should have refused this")
		}
	})
	const vacuumMap = `INSERT INTO house_devices (entity_key, kind, name, is_on, needs_pin, state, map_camera, updated_at)
		VALUES ($1, $2, 'Robot vacuum', FALSE, FALSE, $3, $4, $5)`
	t.Run("a map on a camera", func(t *testing.T) {
		if err := db.ExecForTest(ctx, vacuumMap, "camera.m", "camera", nil, "camera.vacuum_map", foundationAt); err == nil {
			t.Fatal("the schema should have refused this")
		}
	})
	t.Run("one camera the map of two vacuums", func(t *testing.T) {
		if err := db.ExecForTest(ctx, vacuumMap, "vacuum.m1", "vacuum", "docked", "camera.shared_map", foundationAt); err != nil {
			t.Fatal(err)
		}
		if err := db.ExecForTest(ctx, vacuumMap, "vacuum.m2", "vacuum", "docked", "camera.shared_map", foundationAt); err == nil {
			t.Fatal("the schema should have refused this")
		}
	})
	t.Run("a second hub row", func(t *testing.T) {
		if err := db.ExecForTest(ctx, `INSERT INTO house_hub (id, changes) VALUES (2, 0)`); err == nil {
			t.Fatal("the schema should have refused this")
		}
	})
	t.Run("a good light", func(t *testing.T) {
		if err := db.ExecForTest(ctx, insert, "light.ok", "light", "Lamp", "kitchen", "Kitchen", nil, nil, foundationAt); err != nil {
			t.Fatal(err)
		}
	})
}
