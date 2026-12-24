package house

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What a device is.
const (
	kindLight    = "light"
	kindScene    = "scene"
	kindSpeaker  = "speaker"
	kindCamera   = "camera"
	kindLock     = "lock"
	kindGarage   = "garage"
	kindClimate  = "climate"
	kindWasher   = "washer"
	kindDryer    = "dryer"
	kindBins     = "bins"
	otherRoom    = "Other"
	otherRoomKey = "other"
)

// device is one row of house_devices.
type device struct {
	Key      string
	Kind     string
	Name     string
	RoomKey  *string
	RoomName *string
	// IsOn is on, locked, open or playing, by kind.
	IsOn bool
	// Level is a speaker's volume, a climate's target and the minutes a
	// running dryer has left.
	Level  *int
	Inside *int
	Track  *string
	Artist *string
	// NeedsPin says a change to it asks for a parent's PIN.
	NeedsPin   bool
	ChangedGen int64
	IsSample   bool
	UpdatedAt  time.Time
}

const deviceColumns = `entity_key, kind, name, room_key, room_name, is_on, level, inside, track, artist, needs_pin, changed_gen, is_sample, updated_at`

func scanDevice(row store.Row) (device, error) {
	var d device
	err := row.Scan(&d.Key, &d.Kind, &d.Name, &d.RoomKey, &d.RoomName, &d.IsOn, &d.Level, &d.Inside,
		&d.Track, &d.Artist, &d.NeedsPin, &d.ChangedGen, &d.IsSample, &d.UpdatedAt)
	return d, err
}

// listDevices is every device, by kind and name.
func listDevices(ctx context.Context, q store.Querier) ([]device, error) {
	return store.QueryAll(ctx, q, "list house devices", scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices ORDER BY kind, name, entity_key`)
}

// getDevice is one device, store.ErrNotFound when there is none.
func getDevice(ctx context.Context, q store.Querier, key string) (device, error) {
	return store.QueryOne(ctx, q, "get house device "+key, scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices WHERE entity_key = $1`, key)
}

// lightsIn is the lights of a room, store.ErrNotFound for a room with none.
func lightsIn(ctx context.Context, q store.Querier, roomKey string) ([]device, error) {
	lights, err := store.QueryAll(ctx, q, "list the lights of a room", scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices WHERE kind = 'light' AND room_key = $1 ORDER BY name, entity_key`, roomKey)
	if err == nil && len(lights) == 0 {
		return nil, store.ErrNotFound
	}
	return lights, err
}

// change is what a change made at the wall sets: a light or door's state, a
// speaker's play and volume, a climate's target.
type change struct {
	IsOn  *bool
	Level *int
}

// applyChange keeps a change that reached Home Assistant, and stamps the row
// with gen so a sync that began reading earlier does not put it back.
func applyChange(ctx context.Context, q store.Querier, key string, c change, gen int64, at time.Time) (device, error) {
	return store.QueryOne(ctx, q, "keep a house change", scanDevice, `
UPDATE house_devices SET is_on = COALESCE($2, is_on), level = COALESCE($3, level), changed_gen = $4, updated_at = $5
WHERE entity_key = $1 RETURNING `+deviceColumns, key, c.IsOn, c.Level, gen, at)
}

// setNeedsPin keeps a parent's choice of whether a thing asks for the PIN.
func setNeedsPin(ctx context.Context, q store.Querier, key string, needs bool, at time.Time) (device, error) {
	return store.QueryOne(ctx, q, "set whether a house thing needs a PIN", scanDevice, `
UPDATE house_devices SET needs_pin = $2, updated_at = $3 WHERE entity_key = $1 AND kind IN ('light', 'scene', 'speaker', 'lock', 'garage', 'climate') RETURNING `+deviceColumns,
		key, needs, at)
}

// nextChange counts a change that reached Home Assistant and returns its
// number. Call it inside the transaction that keeps the change, so two
// changes never share a number.
func nextChange(ctx context.Context, q store.Querier) (int64, error) {
	return store.QueryOne(ctx, q, "count a house change", store.Value[int64],
		`UPDATE house_hub SET changes = changes + 1 WHERE id = 1 RETURNING changes`)
}

// changesSoFar is how many changes have reached Home Assistant: what a sync
// notes before it reads.
func changesSoFar(ctx context.Context, q store.Querier) (int64, error) {
	return store.QueryOne(ctx, q, "read the house change count", store.Value[int64],
		`SELECT changes FROM house_hub WHERE id = 1`)
}

// syncedAt is when Home Assistant was last read, nil before the first time.
func syncedAt(ctx context.Context, q store.Querier) (*time.Time, error) {
	return store.QueryOne(ctx, q, "read when the house was last read", store.Value[*time.Time],
		`SELECT synced_at FROM house_hub WHERE id = 1`)
}

// markSynced notes that Home Assistant was read.
func markSynced(ctx context.Context, q store.Querier, at time.Time) error {
	return store.ExecOne(ctx, q, "mark the house read", `UPDATE house_hub SET synced_at = $1 WHERE id = 1`, at)
}

// holdsOnlySample says the table holds rows and every one is a seeded one.
func holdsOnlySample(ctx context.Context, q store.Querier) (bool, error) {
	return store.QueryOne(ctx, q, "count the seeded house rows", store.Value[bool],
		`SELECT count(*) > 0 AND count(*) = count(*) FILTER (WHERE is_sample) FROM house_devices`)
}

// deleteSample takes away the seeded rows, before the first real ones land.
func deleteSample(ctx context.Context, q store.Querier) error {
	return store.Exec(ctx, q, "delete the seeded house rows", `DELETE FROM house_devices WHERE is_sample`)
}

// putSynced writes what Home Assistant said of a device. A parent's choice
// (needs_pin) is kept; a row a change made after the read began (gen) is left
// as it is. It says whether the row changed.
func putSynced(ctx context.Context, q store.Querier, d device, gen int64) (bool, error) {
	n, err := store.ExecCount(ctx, q, "keep a device from Home Assistant", `
INSERT INTO house_devices (entity_key, kind, name, room_key, room_name, is_on, level, inside, track, artist, needs_pin, is_sample, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, FALSE, $12)
ON CONFLICT (entity_key) DO UPDATE SET
    kind = EXCLUDED.kind, name = EXCLUDED.name, room_key = EXCLUDED.room_key, room_name = EXCLUDED.room_name,
    is_on = EXCLUDED.is_on, level = EXCLUDED.level, inside = EXCLUDED.inside, track = EXCLUDED.track,
    artist = EXCLUDED.artist, is_sample = FALSE, updated_at = EXCLUDED.updated_at
WHERE house_devices.changed_gen <= $13 AND (house_devices.kind, house_devices.name, house_devices.room_key, house_devices.room_name,
    house_devices.is_on, house_devices.level, house_devices.inside, house_devices.track, house_devices.artist)
    IS DISTINCT FROM (EXCLUDED.kind, EXCLUDED.name, EXCLUDED.room_key, EXCLUDED.room_name,
    EXCLUDED.is_on, EXCLUDED.level, EXCLUDED.inside, EXCLUDED.track, EXCLUDED.artist)`,
		d.Key, d.Kind, d.Name, d.RoomKey, d.RoomName, d.IsOn, d.Level, d.Inside, d.Track, d.Artist, d.NeedsPin, d.UpdatedAt, gen)
	return n > 0, err
}

// deleteGone takes away what Home Assistant no longer has, except what a
// change made after the read began put there.
func deleteGone(ctx context.Context, q store.Querier, keep []string, gen int64) (int, error) {
	return store.ExecCount(ctx, q, "delete what Home Assistant dropped",
		`DELETE FROM house_devices WHERE entity_key <> ALL($1::text[]) AND changed_gen <= $2`, keep, gen)
}

// insertSample writes one seeded device.
func insertSample(ctx context.Context, q store.Querier, d device) error {
	return store.Exec(ctx, q, "keep a seeded house device", `
INSERT INTO house_devices (`+deviceColumns+`)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, TRUE, $13)`,
		d.Key, d.Kind, d.Name, d.RoomKey, d.RoomName, d.IsOn, d.Level, d.Inside, d.Track, d.Artist, d.NeedsPin, d.ChangedGen, d.UpdatedAt)
}
