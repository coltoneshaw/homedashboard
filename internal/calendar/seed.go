package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// Seed writes the sample calendars: one for Colton and one for Haley, each
// with an event of its own, and one event that is on both, so the wall shows
// it once with both of them. Nothing is written when calendars are there.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	now := env.Clock.Now()
	have, err := listFeeds(ctx, env.DB)
	if err != nil {
		return fmt.Errorf("calendar: seed: %w", err)
	}
	if len(have) > 0 {
		return nil
	}
	feeds := map[string]int64{}
	for _, who := range []string{"Colton", "Haley"} {
		person := env.P(who)
		f, err := createFeed(ctx, env.DB, &feed{Ref: "sample-" + who, Name: who}, now)
		if err != nil {
			return fmt.Errorf("calendar: seed: %w", err)
		}
		if _, err := updateFeed(ctx, env.DB, f.ID, &person, showsEverything, now); err != nil {
			return fmt.Errorf("calendar: seed: %w", err)
		}
		feeds[who] = f.ID
	}
	day := func(offset, hour int) time.Time { return env.At(env.Day(offset), hour, 0) }
	samples := []event{
		{FeedID: feeds["Colton"], Ref: "dentist", Title: "Dentist", StartsAt: day(1, 9), EndsAt: day(1, 10)},
		{FeedID: feeds["Haley"], Ref: "book-club", Title: "Book club", StartsAt: day(2, 19), EndsAt: day(2, 21)},
		// The same event on both calendars, written a little differently.
		{FeedID: feeds["Colton"], Ref: "soccer", Title: "Soccer practice", StartsAt: day(3, 17), EndsAt: day(3, 18)},
		{FeedID: feeds["Haley"], Ref: "soccer", Title: "soccer  Practice", StartsAt: day(3, 17), EndsAt: day(3, 18)},
	}
	for i := range samples {
		e := &samples[i]
		e.Etag = "sample"
		if _, err := saveEvent(ctx, env.DB, e, now); err != nil {
			return fmt.Errorf("calendar: seed: %w", err)
		}
	}
	return seedSounds(ctx, env, feeds)
}

// seedSounds writes the wall's sound settings for the sample calendars:
// Colton's chimes ten minutes before, Haley's does not, quiet from 21:00 to
// 07:00, not muted.
func seedSounds(ctx context.Context, env *seed.Env, feeds map[string]int64) error {
	raw, err := json.Marshal(sounds{
		QuietHours: quietHours{Enabled: true, Start: "21:00", End: "07:00"},
		Calendars: []feedSound{
			{FeedID: feeds["Colton"], Chime: true, MinutesBefore: 10},
			{FeedID: feeds["Haley"], Chime: false, MinutesBefore: 5},
		},
	})
	if err != nil {
		return fmt.Errorf("calendar: seed sounds: %w", err)
	}
	if err := env.DB.ModuleSettingsSet(ctx, soundsKey, raw); err != nil {
		return fmt.Errorf("calendar: seed sounds: %w", err)
	}
	return nil
}
