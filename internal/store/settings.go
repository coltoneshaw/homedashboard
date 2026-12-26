package store

import (
	"context"
	"math"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Settings is the household's one row of settings.
type Settings struct {
	// Timezone is an IANA zone name; every local date in the app is in it.
	Timezone string
	// ResetWeekday is the ISO weekday of the weekly reset: 7 is Sunday.
	ResetWeekday int
	// DinnerTime is when dinner is served unless a meal says otherwise.
	DinnerTime dates.TimeOfDay
	// IdleSeconds is how long a wall waits before going back to the family
	// view, unless the device has its own value.
	IdleSeconds int
	// Latitude and Longitude are the household's place in degrees, north and
	// east positive. Both are nil until a parent enters them in Admin.
	Latitude, Longitude *float64
	// HouseholdName is what a parent calls the household, 1 to 40 characters,
	// or empty until it is set.
	HouseholdName string
	// OnboardingStep is where first-time setup stands: "household", "family",
	// "screen" or "done". Done is final.
	OnboardingStep string
	// PhoneQuiet is when phones are sent nothing but what is urgent.
	PhoneQuiet PushQuiet
	// AwaySince is when away mode was turned on, nil while home. AwaySet
	// writes it; a change of settings leaves it as it is.
	AwaySince *time.Time
	UpdatedAt time.Time
}

// Location is the household's timezone. A name that no longer loads (the zone
// database dropped it) falls back to UTC rather than failing every request;
// the API refuses to store one that does not load in the first place.
func (s Settings) Location() *time.Location {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// SettingsParams is what a parent may change.
type SettingsParams struct {
	Timezone     string
	ResetWeekday int
	DinnerTime   dates.TimeOfDay
	IdleSeconds  int
	// Latitude and Longitude are both set or both nil.
	Latitude, Longitude *float64
	// HouseholdName is clean already: trimmed, at most 40 characters.
	HouseholdName string
	// OnboardingStep is the step to store; SettingsChange only. SettingsUpdate
	// leaves the step as it is.
	OnboardingStep string
	// PhoneQuiet is both times or neither; SettingsChange only, too. It writes
	// what it is given, so the zero value turns quiet hours off: carry the
	// current one to keep them.
	PhoneQuiet PushQuiet
}

// The steps of first-time setup, in order. OnboardingDone is final.
const (
	OnboardingHousehold = "household"
	OnboardingFamily    = "family"
	OnboardingScreen    = "screen"
	OnboardingDone      = "done"
)

const settingsColumns = `timezone, reset_weekday, dinner_time, idle_seconds, latitude_microdeg, longitude_microdeg, household_name, onboarding_step, push_quiet_from, push_quiet_to, away_at, updated_at`

func scanSettings(row Row) (Settings, error) {
	var s Settings
	var lat, lon *int32
	err := row.Scan(&s.Timezone, &s.ResetWeekday, &s.DinnerTime, &s.IdleSeconds, &lat, &lon, &s.HouseholdName, &s.OnboardingStep, &s.PhoneQuiet.From, &s.PhoneQuiet.To, &s.AwaySince, &s.UpdatedAt)
	s.Latitude, s.Longitude = fromMicro(lat), fromMicro(lon)
	return s, err
}

// SettingsGet returns the household settings. The row always exists: the
// migration inserts it.
func (db *DB) SettingsGet(ctx context.Context) (Settings, error) {
	return QueryOne(ctx, db, "get settings", scanSettings,
		`SELECT `+settingsColumns+` FROM household_settings WHERE id = 1`)
}

// SettingsUpdate replaces the household settings.
func (db *DB) SettingsUpdate(ctx context.Context, p SettingsParams) (Settings, error) {
	return QueryOne(ctx, db, "update settings", scanSettings, `
		UPDATE household_settings
		SET timezone = $1, reset_weekday = $2, dinner_time = $3, idle_seconds = $4, latitude_microdeg = $5, longitude_microdeg = $6, household_name = $7, updated_at = $8
		WHERE id = 1
		RETURNING `+settingsColumns,
		p.Timezone, p.ResetWeekday, p.DinnerTime, p.IdleSeconds, toMicro(p.Latitude), toMicro(p.Longitude), p.HouseholdName, db.Now())
}

// SettingsChange reads the settings row under a lock, lets change turn it
// into what to store, and writes that, all in one transaction. Two changes
// at once run one after the other, each seeing the other's result, so a save
// that sends only some fields never puts back another's old value. An error
// from change is returned as it is and nothing is written.
func (db *DB) SettingsChange(ctx context.Context, change func(cur Settings) (SettingsParams, error)) (Settings, error) {
	var out Settings
	err := db.InTx(ctx, func(tx Tx) error {
		cur, err := QueryOne(ctx, tx, "lock settings", scanSettings,
			`SELECT `+settingsColumns+` FROM household_settings WHERE id = 1 FOR UPDATE`)
		if err != nil {
			return err
		}
		p, err := change(cur)
		if err != nil {
			return err
		}
		out, err = QueryOne(ctx, tx, "update settings", scanSettings, `
			UPDATE household_settings
			SET timezone = $1, reset_weekday = $2, dinner_time = $3, idle_seconds = $4, latitude_microdeg = $5, longitude_microdeg = $6, household_name = $7, onboarding_step = CASE WHEN onboarding_step = 'done' THEN 'done' ELSE $8 END, push_quiet_from = $9, push_quiet_to = $10, updated_at = $11
			WHERE id = 1
			RETURNING `+settingsColumns,
			p.Timezone, p.ResetWeekday, p.DinnerTime, p.IdleSeconds, toMicro(p.Latitude), toMicro(p.Longitude), p.HouseholdName, p.OnboardingStep, p.PhoneQuiet.From, p.PhoneQuiet.To, db.Now())
		return err
	})
	return out, err
}

// SettingsSetTimezoneTx sets the household's zone, in a transaction.
func (db *DB) SettingsSetTimezoneTx(ctx context.Context, tx Tx, zone string) error {
	return ExecOne(ctx, tx, "set timezone", `
		UPDATE household_settings SET timezone = $1, updated_at = $2 WHERE id = 1`, zone, db.Now())
}

// SettingsSetupTx writes what first-time setup was given, in the transaction
// that makes the first parent and the screen: the name when one was given
// (already cleaned), and the step it leaves the household on.
func (db *DB) SettingsSetupTx(ctx context.Context, tx Tx, name, step string) error {
	return ExecOne(ctx, tx, "set up the household", `
		UPDATE household_settings SET household_name = $1, onboarding_step = $2, updated_at = $3 WHERE id = 1`,
		name, step, db.Now())
}

// The place is kept in millionths of a degree, because the schema holds no
// fractions; everywhere else it is degrees.
func toMicro(deg *float64) *int32 {
	if deg == nil {
		return nil
	}
	m := int32(math.Round(*deg * 1e6))
	return &m
}

func fromMicro(m *int32) *float64 {
	if m == nil {
		return nil
	}
	deg := float64(*m) / 1e6
	return &deg
}
