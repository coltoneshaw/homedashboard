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
	kindVacuum   = "vacuum"
	kindSwitch   = "switch"
	kindSensor   = "sensor"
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
	// IsOn is on, locked, open, playing or a yes or no sensor's yes, by
	// kind.
	IsOn bool
	// Level is a speaker's volume, a climate's target, the minutes a
	// running dryer has left and a vacuum's battery.
	Level  *int
	Inside *int
	Track  *string
	Artist *string
	// NeedsPin says a change to it asks for a parent's PIN.
	NeedsPin   bool
	ChangedGen int64
	// Low and High are the range the heating may be set to.
	Low, High *int
	// State is a vacuum's: docked, cleaning, paused, returning, idle, error
	// or unreachable. A light, speaker, door, garage or heating Home
	// Assistant cannot reach is unreachable; nil otherwise.
	State *string
	// CanCleanRooms says a vacuum advertises Home Assistant's clean-area
	// feature; AskedRooms is the names of the rooms last asked of it, kept
	// while it cleans or is paused.
	CanCleanRooms bool
	AskedRooms    []string
	// MapCamera is the camera a parent picked as a vacuum's map. It is kept
	// whatever Home Assistant says, the camera gone or not.
	MapCamera *string
	// What is what a sensor measures; Reading is its number as text with
	// at most one decimal and Unit its unit. Nil for anything else.
	What    *string
	Reading *string
	Unit    *string
	// IsGone says Home Assistant stopped saying it.
	IsGone    bool
	IsSample  bool
	UpdatedAt time.Time
}

const deviceColumns = `entity_key, kind, name, room_key, room_name, is_on, level, inside, track, artist, needs_pin, changed_gen, range_low, range_high, state, is_gone, is_sample, updated_at, can_clean_rooms, asked_rooms, map_camera, what, reading, unit`

func scanDevice(row store.Row) (device, error) {
	var d device
	err := row.Scan(&d.Key, &d.Kind, &d.Name, &d.RoomKey, &d.RoomName, &d.IsOn, &d.Level, &d.Inside,
		&d.Track, &d.Artist, &d.NeedsPin, &d.ChangedGen, &d.Low, &d.High, &d.State, &d.IsGone, &d.IsSample, &d.UpdatedAt,
		&d.CanCleanRooms, &d.AskedRooms, &d.MapCamera, &d.What, &d.Reading, &d.Unit)
	return d, err
}

// listDevices is every device, by kind and name.
func listDevices(ctx context.Context, q store.Querier) ([]device, error) {
	return store.QueryAll(ctx, q, "list house devices", scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices WHERE NOT is_gone ORDER BY kind, name, entity_key`)
}

// getDevice is one device, store.ErrNotFound when there is none.
func getDevice(ctx context.Context, q store.Querier, key string) (device, error) {
	return store.QueryOne(ctx, q, "get house device "+key, scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices WHERE entity_key = $1 AND NOT is_gone`, key)
}

// lightsIn is the lights of a room, store.ErrNotFound for a room with none.
func lightsIn(ctx context.Context, q store.Querier, roomKey string) ([]device, error) {
	lights, err := store.QueryAll(ctx, q, "list the lights of a room", scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices WHERE kind = 'light' AND room_key = $1 AND NOT is_gone ORDER BY name, entity_key`, roomKey)
	if err == nil && len(lights) == 0 {
		return nil, store.ErrNotFound
	}
	return lights, err
}

// change is what a change made at the wall sets: a light or door's state, a
// speaker's play and volume, a climate's target, a vacuum's state.
type change struct {
	IsOn  *bool
	Level *int
	State *string
	// SetsAsked replaces a vacuum's asked rooms with Asked: nil clears them.
	SetsAsked bool
	Asked     []string
}

// applyChange keeps a change that reached Home Assistant, and stamps the row
// with gen so a sync that began reading earlier does not put it back. A change
// that took clears unreachable, except on a climate still without its reading,
// which the schema lets lack numbers only while unreachable.
func applyChange(ctx context.Context, q store.Querier, key string, c change, gen int64, at time.Time) (device, error) {
	return store.QueryOne(ctx, q, "keep a house change", scanDevice, `
UPDATE house_devices SET is_on = COALESCE($2, is_on), level = COALESCE($3, level), state = CASE WHEN kind = 'vacuum' THEN COALESCE($6, state) WHEN kind = 'climate' AND inside IS NULL THEN state END,
    asked_rooms = CASE WHEN $7 THEN $8::text[] ELSE asked_rooms END, changed_gen = $4, updated_at = $5
WHERE entity_key = $1 AND NOT is_gone RETURNING `+deviceColumns, key, c.IsOn, c.Level, gen, at, c.State, c.SetsAsked, c.Asked)
}

// setNeedsPin keeps a parent's choice of whether a thing asks for the PIN.
func setNeedsPin(ctx context.Context, q store.Querier, key string, needs bool, at time.Time) (device, error) {
	return store.QueryOne(ctx, q, "set whether a house thing needs a PIN", scanDevice, `
UPDATE house_devices SET needs_pin = $2, updated_at = $3 WHERE entity_key = $1 AND NOT is_gone AND kind IN ('light', 'scene', 'speaker', 'lock', 'garage', 'climate', 'vacuum', 'switch') RETURNING `+deviceColumns,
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

// markSynced notes that Home Assistant was read.
func markSynced(ctx context.Context, q store.Querier, at time.Time) error {
	return store.ExecOne(ctx, q, "mark the house read", `UPDATE house_hub SET synced_at = $1 WHERE id = 1`, at)
}

// holdsOnlySample says the table holds rows and every one is a seeded one.
func holdsOnlySample(ctx context.Context, q store.Querier) (bool, error) {
	return store.QueryOne(ctx, q, "count the seeded house rows", store.Value[bool],
		`SELECT count(*) > 0 AND count(*) = count(*) FILTER (WHERE is_sample) FROM house_devices WHERE NOT is_gone`)
}

// deleteSample takes away the seeded rows, before the first real ones land.
func deleteSample(ctx context.Context, q store.Querier) error {
	if err := store.Exec(ctx, q, "delete the seeded house rows", `DELETE FROM house_devices WHERE is_sample`); err != nil {
		return err
	}
	return store.Exec(ctx, q, "delete the seeded house areas", `DELETE FROM house_areas WHERE is_sample`)
}

// putSynced writes what Home Assistant said of a device. A parent's choice
// (needs_pin) is kept, and a thing that was gone comes back as the parent
// left it; a row a change made after the read began (gen) is left as it is.
// It says whether the row changed.
func putSynced(ctx context.Context, q store.Querier, d *device, gen int64) (bool, error) {
	n, err := store.ExecCount(ctx, q, "keep a device from Home Assistant", `
INSERT INTO house_devices (entity_key, kind, name, room_key, room_name, is_on, level, inside, track, artist, needs_pin, range_low, range_high, state, can_clean_rooms, what, reading, unit, is_gone, is_sample, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $16, $17, $18, $19, $20, FALSE, FALSE, $14)
ON CONFLICT (entity_key) DO UPDATE SET
    kind = EXCLUDED.kind, name = EXCLUDED.name, room_key = EXCLUDED.room_key, room_name = EXCLUDED.room_name,
    is_on = EXCLUDED.is_on, level = EXCLUDED.level, inside = EXCLUDED.inside, track = EXCLUDED.track,
    artist = EXCLUDED.artist, range_low = EXCLUDED.range_low, range_high = EXCLUDED.range_high, state = EXCLUDED.state,
    can_clean_rooms = EXCLUDED.can_clean_rooms, what = EXCLUDED.what, reading = EXCLUDED.reading, unit = EXCLUDED.unit,
    asked_rooms = CASE WHEN EXCLUDED.state IN ('cleaning', 'paused') THEN house_devices.asked_rooms END,
    is_gone = FALSE, is_sample = FALSE, updated_at = EXCLUDED.updated_at
WHERE house_devices.changed_gen <= $15 AND (house_devices.kind, house_devices.name, house_devices.room_key, house_devices.room_name,
    house_devices.is_on, house_devices.level, house_devices.inside, house_devices.track, house_devices.artist,
    house_devices.range_low, house_devices.range_high, house_devices.state, house_devices.can_clean_rooms,
    house_devices.asked_rooms, house_devices.what, house_devices.reading, house_devices.unit, house_devices.is_gone)
    IS DISTINCT FROM (EXCLUDED.kind, EXCLUDED.name, EXCLUDED.room_key, EXCLUDED.room_name,
    EXCLUDED.is_on, EXCLUDED.level, EXCLUDED.inside, EXCLUDED.track, EXCLUDED.artist,
    EXCLUDED.range_low, EXCLUDED.range_high, EXCLUDED.state, EXCLUDED.can_clean_rooms,
    CASE WHEN EXCLUDED.state IN ('cleaning', 'paused') THEN house_devices.asked_rooms END,
    EXCLUDED.what, EXCLUDED.reading, EXCLUDED.unit, FALSE)`,
		d.Key, d.Kind, d.Name, d.RoomKey, d.RoomName, d.IsOn, d.Level, d.Inside, d.Track, d.Artist, d.NeedsPin, d.Low, d.High,
		d.UpdatedAt, gen, d.State, d.CanCleanRooms, d.What, d.Reading, d.Unit)
	return n > 0, err
}

// markGone hides what Home Assistant no longer says, except what a change
// made after the read began put there. The row stays with a parent's choice.
func markGone(ctx context.Context, q store.Querier, keep []string, gen int64, at time.Time) (int, error) {
	return store.ExecCount(ctx, q, "hide what Home Assistant dropped", `
UPDATE house_devices SET is_gone = TRUE, updated_at = $3
WHERE NOT is_gone AND NOT is_sample AND entity_key <> ALL($1::text[]) AND changed_gen <= $2`, keep, gen, at)
}

// holdsDevices says some device is kept, seeded or not, gone or not.
func holdsDevices(ctx context.Context, q store.Querier) (bool, error) {
	return store.QueryOne(ctx, q, "count the house rows", store.Value[bool], `SELECT EXISTS (SELECT 1 FROM house_devices)`)
}

// insertSample writes one seeded device.
func insertSample(ctx context.Context, q store.Querier, d *device) error {
	return store.Exec(ctx, q, "keep a seeded house device", `
INSERT INTO house_devices (`+deviceColumns+`)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $16, FALSE, TRUE, $15, $17, NULL, NULL, $18, $19, $20)`,
		d.Key, d.Kind, d.Name, d.RoomKey, d.RoomName, d.IsOn, d.Level, d.Inside, d.Track, d.Artist, d.NeedsPin, d.ChangedGen,
		d.Low, d.High, d.UpdatedAt, d.State, d.CanCleanRooms, d.What, d.Reading, d.Unit)
}

// listSettable is every thing a parent chooses the PIN for, the ones Home
// Assistant has stopped saying included.
func listSettable(ctx context.Context, q store.Querier) ([]device, error) {
	return store.QueryAll(ctx, q, "list the house things with a PIN choice", scanDevice,
		`SELECT `+deviceColumns+` FROM house_devices WHERE kind = ANY($1) ORDER BY kind, name, entity_key`,
		[]string{kindLight, kindScene, kindSpeaker, kindLock, kindGarage, kindClimate, kindVacuum, kindSwitch})
}

// area is one of Home Assistant's areas, by its own id. Home Assistant
// stopping naming it marks it gone; it is never deleted by a read.
type area struct {
	Key       string
	Name      string
	IsGone    bool
	IsSample  bool
	UpdatedAt time.Time
}

const areaColumns = `area_key, name, is_gone, is_sample, updated_at`

func scanArea(row store.Row) (area, error) {
	var a area
	err := row.Scan(&a.Key, &a.Name, &a.IsGone, &a.IsSample, &a.UpdatedAt)
	return a, err
}

// putAreas writes the areas Home Assistant named, bringing back any that were
// gone, and hides the ones it did not name. It says how many rows changed.
func putAreas(ctx context.Context, q store.Querier, keys, names []string, at time.Time) (int, error) {
	put, err := store.ExecCount(ctx, q, "keep the areas from Home Assistant", `
INSERT INTO house_areas (area_key, name, is_gone, is_sample, updated_at)
SELECT k, n, FALSE, FALSE, $3 FROM unnest($1::text[], $2::text[]) AS a (k, n)
ON CONFLICT (area_key) DO UPDATE SET name = EXCLUDED.name, is_gone = FALSE, is_sample = FALSE, updated_at = EXCLUDED.updated_at
WHERE (house_areas.name, house_areas.is_gone, house_areas.is_sample) IS DISTINCT FROM (EXCLUDED.name, FALSE, FALSE)`, keys, names, at)
	if err != nil {
		return 0, err
	}
	gone, err := store.ExecCount(ctx, q, "hide the areas Home Assistant dropped", `
UPDATE house_areas SET is_gone = TRUE, updated_at = $2 WHERE NOT is_gone AND NOT is_sample AND area_key <> ALL($1::text[])`, keys, at)
	return put + gone, err
}

// insertSampleArea writes one seeded area.
func insertSampleArea(ctx context.Context, q store.Querier, a *area) error {
	return store.Exec(ctx, q, "keep a seeded house area", `
INSERT INTO house_areas (`+areaColumns+`) VALUES ($1, $2, FALSE, TRUE, $3)`, a.Key, a.Name, a.UpdatedAt)
}

// listAreas is every area Home Assistant names now, by name.
func listAreas(ctx context.Context, q store.Querier) ([]area, error) {
	return store.QueryAll(ctx, q, "list the house areas", scanArea,
		`SELECT `+areaColumns+` FROM house_areas WHERE NOT is_gone ORDER BY name, area_key`)
}

// tick is a parent's tick: an area a vacuum offers to clean.
type tick struct {
	VacuumKey string
	AreaKey   string
	// Name is the area's, for the reads that join it.
	Name string
}

func scanTick(row store.Row) (tick, error) {
	var t tick
	err := row.Scan(&t.VacuumKey, &t.AreaKey, &t.Name)
	return t, err
}

// listTicks is every tick on an area Home Assistant names now, by vacuum and
// the area's name. A tick on a gone area is kept and not listed.
func listTicks(ctx context.Context, q store.Querier) ([]tick, error) {
	return store.QueryAll(ctx, q, "list the vacuum rooms", scanTick, `
SELECT t.vacuum_key, t.area_key, a.name FROM house_vacuum_rooms t JOIN house_areas a ON a.area_key = t.area_key
WHERE NOT a.is_gone ORDER BY t.vacuum_key, a.name, t.area_key`)
}

// setTicks makes the ticks on a vacuum among the areas named now exactly
// keys. A tick on an area Home Assistant does not name now is left alone.
func setTicks(ctx context.Context, q store.Querier, vacuum string, keys []string) error {
	err := store.Exec(ctx, q, "clear the vacuum rooms", `
DELETE FROM house_vacuum_rooms t USING house_areas a
WHERE t.vacuum_key = $1 AND a.area_key = t.area_key AND NOT a.is_gone AND t.area_key <> ALL($2::text[])`, vacuum, keys)
	if err != nil {
		return err
	}
	return store.Exec(ctx, q, "tick the vacuum rooms", `
INSERT INTO house_vacuum_rooms (vacuum_key, area_key)
SELECT $1, a.area_key FROM house_areas a WHERE NOT a.is_gone AND a.area_key = ANY($2::text[])
ON CONFLICT (vacuum_key, area_key) DO NOTHING`, vacuum, keys)
}

// setMap keeps the camera a parent picked as a vacuum's map, or takes the
// pick away with nil. The unique index refuses a camera another vacuum has.
func setMap(ctx context.Context, q store.Querier, key string, camera *string, at time.Time) (device, error) {
	return store.QueryOne(ctx, q, "set a vacuum's map", scanDevice, `
UPDATE house_devices SET map_camera = $2, updated_at = $3 WHERE entity_key = $1 AND kind = 'vacuum' AND NOT is_gone RETURNING `+deviceColumns,
		key, camera, at)
}

// listMaps is every camera some vacuum has as its map, the vacuum gone or
// not, by the vacuum's key.
func listMaps(ctx context.Context, q store.Querier) (map[string]string, error) {
	type pick struct{ Vacuum, Camera string }
	picks, err := store.QueryAll(ctx, q, "list the vacuums' maps", func(row store.Row) (pick, error) {
		var p pick
		err := row.Scan(&p.Vacuum, &p.Camera)
		return p, err
	}, `SELECT entity_key, map_camera FROM house_devices WHERE map_camera IS NOT NULL ORDER BY entity_key`)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(picks))
	for _, p := range picks {
		out[p.Camera] = p.Vacuum
	}
	return out, nil
}
