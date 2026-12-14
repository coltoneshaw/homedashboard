package store

import (
	"context"
	"fmt"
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
	UpdatedAt   time.Time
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
}

const settingsColumns = `timezone, reset_weekday, dinner_time, idle_seconds, updated_at`

// SettingsGet returns the household settings. The row always exists: the
// migration inserts it.
func (db *DB) SettingsGet(ctx context.Context) (Settings, error) {
	var s Settings
	err := db.pool.QueryRow(ctx, `SELECT `+settingsColumns+` FROM household_settings WHERE id = 1`).
		Scan(&s.Timezone, &s.ResetWeekday, &s.DinnerTime, &s.IdleSeconds, &s.UpdatedAt)
	if err != nil {
		return Settings{}, fmt.Errorf("store: get settings: %w", pgErr(err))
	}
	return s, nil
}

// SettingsUpdate replaces the household settings.
func (db *DB) SettingsUpdate(ctx context.Context, p SettingsParams) (Settings, error) {
	var s Settings
	err := db.pool.QueryRow(ctx, `
		UPDATE household_settings
		SET timezone = $1, reset_weekday = $2, dinner_time = $3, idle_seconds = $4, updated_at = $5
		WHERE id = 1
		RETURNING `+settingsColumns,
		p.Timezone, p.ResetWeekday, p.DinnerTime, p.IdleSeconds, db.now()).
		Scan(&s.Timezone, &s.ResetWeekday, &s.DinnerTime, &s.IdleSeconds, &s.UpdatedAt)
	if err != nil {
		return Settings{}, fmt.Errorf("store: update settings: %w", pgErr(err))
	}
	return s, nil
}
