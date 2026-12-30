package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Seed writes the sample calendars: one for Alex and one for Jo, each
// with an event of its own, one event that is on both, so the wall shows
// it once with both of them, Fi's school calendar, which is hidden, and
// Fi's own, seen by Fi alone, whose next event starts soon. It turns the
// time-to-leave alert on and runs it once, so Fi's alert is up. Nothing is
// written when calendars are there.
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
	// Fi's own calendar, which only Fi sees: its next event starts soon, so
	// the leave alert is up for Fi alone when the seed is done.
	fiFeed, err := seedOwnFeed(ctx, env, fi, now)
	if err != nil {
		return err
	}
	feeds["Fi"] = fiFeed
	day := func(offset, hour int) time.Time { return env.At(env.Day(offset), hour, 0) }
	today := func(hour int) time.Time { return env.At(env.Today, hour, 0) }
	// Today's own: relative to the clock's day, not the week, so Today's leave
	// times and tomorrow's plan answer something whatever day it is seeded.
	near := func(offset, hour int) time.Time { return env.At(env.Today.AddDays(offset), hour, 0) }
	soon := now.Add(20 * time.Minute).Truncate(time.Minute)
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
		{FeedID: feeds["Fi"], Ref: "art-club", Title: "Art club", StartsAt: soon, EndsAt: soon.Add(time.Hour), Location: "Library"},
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
	if err := seedLeave(ctx, env); err != nil {
		return err
	}
	// The alert is raised the way the minute job raises it.
	if err := s.Leave(ctx); err != nil {
		return fmt.Errorf("calendar: seed: %w", err)
	}
	return nil
}

// seedOwnFeed makes Fi's own calendar, shown in full but seen by Fi alone.
func seedOwnFeed(ctx context.Context, env *seed.Env, fi int64, now time.Time) (int64, error) {
	f, err := createFeed(ctx, env.DB, &feed{Ref: samplePrefix + "Fi", Name: "Fi"}, now)
	if err != nil {
		return 0, fmt.Errorf("calendar: seed: %w", err)
	}
	if _, err := updateFeed(ctx, env.DB, f.ID, &fi, showsEverything, nil, now); err != nil {
		return 0, fmt.Errorf("calendar: seed: %w", err)
	}
	err = env.DB.InTx(ctx, func(tx store.Tx) error {
		return kit.ShowAtStart(ctx, tx, ID, kit.OnlyPeople(fi), feedThing(f.ID))
	})
	if err != nil {
		return 0, fmt.Errorf("calendar: seed: %w", err)
	}
	return f.ID, nil
}

// seedLeave turns the time-to-leave alert on, half an hour before. The
// seeded calendars are kept here, so their events with a place alert.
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
