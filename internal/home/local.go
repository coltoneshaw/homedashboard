package home

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Local is "now" where the household lives.
type Local struct {
	// Now is the clock's time, in Loc.
	Now time.Time
	// Today is the local date.
	Today dates.Date
	// Loc is the household's timezone.
	Loc *time.Location
	// Settings are the household settings the zone was read from.
	Settings store.Settings
}

// Monday is the Monday of the current local week.
func (l Local) Monday() dates.Date { return l.Today.Monday() }

// LocalNow reads the household's timezone and returns the clock's time in it.
// Every "today" in the app comes from here.
func LocalNow(ctx context.Context, d Deps) (Local, error) {
	settings, err := d.DB.SettingsGet(ctx)
	if err != nil {
		return Local{}, fmt.Errorf("home: local time: %w", err)
	}
	loc := settings.Location()
	now := d.Clock.Now().In(loc)
	return Local{Now: now, Today: dates.Of(now), Loc: loc, Settings: settings}, nil
}
