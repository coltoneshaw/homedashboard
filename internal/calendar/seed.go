package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// Seed writes the sample calendars: one for Alex and one for Jo, each
// with an event of its own, one event that is on both, so the wall shows
// it once with both of them, and Fi's calendar, which is hidden. It turns
// the time-to-leave alert on. Nothing is written when calendars are there.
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
	for _, who := range []string{"Alex", "Jo", "Jo health"} {
		person := env.P(strings.TrimSuffix(who, " health"))
		health := who != strings.TrimSuffix(who, " health")
		f, err := createFeed(ctx, env.DB, &feed{Ref: samplePrefix + who, Name: who}, now)
		if err != nil {
			return fmt.Errorf("calendar: seed: %w", err)
		}
		if _, err := updateFeed(ctx, env.DB, f.ID, &person, showsEverything, &health, now); err != nil {
			return fmt.Errorf("calendar: seed: %w", err)
		}
		feeds[who] = f.ID
	}
	// Nobody is connected by the seed: a seeded build says its calendar is
	// sample until a parent connects a real one.
	// A calendar a parent has not shown: it starts hidden, so what it holds is never on the
	// wall. Today's tests rely on it to show that a hidden event is left out.
	hiddenFeed, err := createFeed(ctx, env.DB, &feed{Ref: "sample-Fi school", Name: "Fi school"}, now)
	if err != nil {
		return fmt.Errorf("calendar: seed: %w", err)
	}
	fi := env.P("Fi")
	if _, err := updateFeed(ctx, env.DB, hiddenFeed.ID, &fi, showsHidden, nil, now); err != nil {
		return fmt.Errorf("calendar: seed: %w", err)
	}
	feeds["Fi school"] = hiddenFeed.ID
	day := func(offset, hour int) time.Time { return env.At(env.Day(offset), hour, 0) }
	today := func(hour int) time.Time { return env.At(env.Today, hour, 0) }
	// Today's own: relative to the clock's day, not the week, so Today's leave
	// times and tomorrow's plan answer something whatever day it is seeded.
	near := func(offset, hour int) time.Time { return env.At(env.Today.AddDays(offset), hour, 0) }
	samples := []event{
		{FeedID: feeds["Jo"], Ref: "school-run", Title: "School run", StartsAt: near(0, 8), EndsAt: near(0, 9), Location: "Maple Street School"},
		{FeedID: feeds["Alex"], Ref: "standup", Title: "Team stand-up", StartsAt: near(0, 9), EndsAt: near(0, 10)},
		{FeedID: feeds["Alex"], Ref: "tomorrow-eye-test", Title: "Eye test", StartsAt: near(1, 9), EndsAt: near(1, 10), Location: "Clear Optics"},
		{FeedID: feeds["Jo"], Ref: "tomorrow-swim", Title: "Swim class", StartsAt: near(1, 16), EndsAt: near(1, 17), Location: "Rec center"},
		{FeedID: feeds["Alex"], Ref: "dentist", Title: "Dentist", StartsAt: day(1, 9), EndsAt: day(1, 10), Location: "Smile Dental"},
		{FeedID: feeds["Jo"], Ref: "book-club", Title: "Book club", StartsAt: day(2, 19), EndsAt: day(2, 21), Location: "Luigi's"},
		// The same event on both calendars, written a little differently.
		{FeedID: feeds["Alex"], Ref: "soccer", Title: "Soccer practice", StartsAt: day(3, 17), EndsAt: day(3, 18), Location: "Rec center"},
		{FeedID: feeds["Jo"], Ref: "soccer", Title: "soccer  Practice", StartsAt: day(3, 17), EndsAt: day(3, 18), Location: "Rec center"},
		{FeedID: feeds["Jo"], Ref: "piano", Title: "Piano lesson", StartsAt: day(4, 16), EndsAt: day(4, 17), Location: "Music school"},
		{FeedID: feeds["Alex"], Ref: "council", Title: "Council meeting", StartsAt: day(5, 18), EndsAt: day(5, 20), Location: "Town hall"},
		{FeedID: feeds["Alex"], Ref: "conference", Title: "Conference", StartsAt: day(8, 0), EndsAt: day(10, 0), AllDay: true, Location: "Denver"},
		// Today: the same event on both calendars (the Day tile's merged block), and
		// one more of the same name at another time, which stays a separate event.
		{FeedID: feeds["Alex"], Ref: "pickup", Title: "Pick up Fi", StartsAt: today(15), EndsAt: today(16), Location: "School"},
		{FeedID: feeds["Jo"], Ref: "pickup", Title: "Pick up Fi", StartsAt: today(15), EndsAt: today(16), Location: "School"},
		{FeedID: feeds["Jo"], Ref: "pickup-late", Title: "Pick up Fi", StartsAt: today(17), EndsAt: today(18), Location: "Rec center"},
		// On the hidden calendar: if it were shown, Fi would have a leave time of 8:00 today.
		{FeedID: feeds["Fi school"], Ref: "hidden-trip", Title: "Hidden school trip", StartsAt: near(0, 8), EndsAt: near(0, 9)},
		{FeedID: feeds["Fi school"], Ref: "hidden-tomorrow", Title: "Hidden tomorrow trip", StartsAt: near(1, 8), EndsAt: near(1, 9)},
		// A health calendar: it goes out as "Appointment", with no place.
		{FeedID: feeds["Jo health"], Ref: "checkup", Title: "Jo's check-up", StartsAt: day(6, 10), EndsAt: day(6, 11), Location: "Children's clinic", Notes: "Bring the forms"},
	}
	for i := range samples {
		e := &samples[i]
		e.Etag = "sample"
		if _, err := saveEvent(ctx, env.DB, e, now); err != nil {
			return fmt.Errorf("calendar: seed: %w", err)
		}
	}
	if err := seedSounds(ctx, env, feeds); err != nil {
		return err
	}
	return seedLeave(ctx, env)
}

// seedLeave turns the time-to-leave alert on, half an hour before. The
// seeded calendars are not connected, so it alerts once a parent connects
// a calendar that is read.
func seedLeave(ctx context.Context, env *seed.Env) error {
	raw, err := json.Marshal(Settings{LeaveAlert: true, LeaveMinutes: leaveMinutesDefault})
	if err != nil {
		return fmt.Errorf("calendar: seed leave: %w", err)
	}
	if err := env.DB.ModuleSettingsSet(ctx, ID, raw); err != nil {
		return fmt.Errorf("calendar: seed leave: %w", err)
	}
	return nil
}

// seedSounds writes the wall's sound settings for the sample calendars:
// Alex's chimes ten minutes before, Jo's does not, quiet from 21:00 to
// 07:00, not muted.
func seedSounds(ctx context.Context, env *seed.Env, feeds map[string]int64) error {
	raw, err := json.Marshal(sounds{
		QuietHours: quietHours{Enabled: true, Start: "21:00", End: "07:00"},
		Calendars: []feedSound{
			{FeedID: feeds["Alex"], Chime: true, MinutesBefore: 10},
			{FeedID: feeds["Jo"], Chime: false, MinutesBefore: 5},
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
