package today_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// dayWorld is a household in a zone with the clock at a local time.
type dayWorld struct {
	env    *apitest.Env
	loc    *time.Location
	today  dates.Date
	people []store.Person
}

func newDayWorld(t *testing.T, zone string, y int, m time.Month, d, hour int) *dayWorld {
	t.Helper()
	env := moduletest.New(t)
	st, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.DB.SettingsUpdate(t.Context(), store.SettingsParams{
		Timezone: zone, ResetWeekday: st.ResetWeekday, DinnerTime: dates.TimeOfDay{Hour: 18, Minute: 30}, IdleSeconds: st.IdleSeconds,
	}); err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	env.Clock.Set(time.Date(y, m, d, hour, 0, 0, 0, loc))
	return &dayWorld{env: env, loc: loc, today: dates.New(y, m, d), people: env.People(t)}
}

func (w *dayWorld) event(t *testing.T, feedName, shows string, person *int64, title string, start, end time.Time, allDay bool) {
	t.Helper()
	err := w.env.DB.InTx(t.Context(), func(tx store.Tx) error {
		id, err := store.QueryOne(t.Context(), tx, "feed", store.Value[int64], `
			INSERT INTO calendar_feeds (outside_ref, name, shows, can_write, is_health, person_id, created_at, updated_at)
			VALUES ($1, $1, $2, FALSE, FALSE, $3, $4, $4) RETURNING id`, feedName, shows, person, start)
		if err != nil {
			return err
		}
		_, err = store.QueryOne(t.Context(), tx, "event", store.Value[int64], `
			INSERT INTO calendar_events (feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at, location)
			VALUES ($1, 'e', 'e', $2, $3, $4, $5, $3, $3, '') RETURNING id`, id, title, start, end, allDay)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (w *dayWorld) dinner(t *testing.T, title string, cook *int64) {
	t.Helper()
	err := store.Exec(t.Context(), w.env.DB, "plan", `
		INSERT INTO meal_plan (on_date, title, cook_person_id, created_at, updated_at) VALUES ($1, $2, $3, now(), now())`,
		w.today, title, cook)
	if err != nil {
		t.Fatal(err)
	}
}

func (w *dayWorld) get(t *testing.T, c *apitest.Client, person int64) wire.PersonDay {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/today/day?personId="+strconv.FormatInt(person, 10), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.PersonDay](t, resp)
}

func titles(items []wire.DayItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Title)
	}
	return out
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A person's day is their calendars and the family's, all-day first, with
// the dinner at its serve time and the cook marked.
func TestPersonDayIsTheirEventsAndTheDinner(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		zone   string
		y      int
		m      time.Month
		d      int
		dinner bool
		cooks  bool
		want   []string
	}{
		{"no dinner planned", "America/Chicago", 2026, time.June, 10, false, false, []string{"Holiday", "Dentist", "Stand-up", "Late shift"}},
		{"dinner planned", "America/Chicago", 2026, time.June, 10, true, true, []string{"Holiday", "Dentist", "Stand-up", "Pasta", "Late shift"}},
		{"spring forward", "America/Chicago", 2026, time.March, 8, true, false, []string{"Holiday", "Dentist", "Stand-up", "Pasta", "Late shift"}},
		{"fall back", "America/Chicago", 2026, time.November, 1, true, false, []string{"Holiday", "Dentist", "Stand-up", "Pasta", "Late shift"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newDayWorld(t, tc.zone, tc.y, tc.m, tc.d, 8)
			me, other := w.people[0].ID, w.people[1].ID
			at := func(h, m int) time.Time { return w.today.At(w.loc, h, m) }
			w.event(t, "Holiday", "everything", nil, "Holiday", w.today.Start(w.loc), w.today.AddDays(1).Start(w.loc), true)
			w.event(t, "Mine", "everything", &me, "Dentist", at(7, 0), at(8, 0), false)
			w.event(t, "Mine again", "everything", &me, "Stand-up", at(9, 0), at(9, 30), false)
			// Began yesterday evening, runs past midnight.
			w.event(t, "Night", "everything", &me, "Late shift", at(21, 0), w.today.AddDays(1).At(w.loc, 2, 0), false)
			w.event(t, "Theirs", "everything", &other, "Not mine", at(10, 0), at(11, 0), false)
			if tc.dinner {
				var cook *int64
				if tc.cooks {
					cook = &me
				}
				w.dinner(t, "Pasta", cook)
			}
			day := w.get(t, w.env.AsParent(t), me)
			if !same(titles(day.Items), tc.want) {
				t.Fatalf("items %v, want %v", titles(day.Items), tc.want)
			}
			if day.Date != w.today.String() || day.IsMoreForParents {
				t.Errorf("date %s, more %v", day.Date, day.IsMoreForParents)
			}
			for _, it := range day.Items {
				switch it.Title {
				case "Holiday":
					if !it.IsAllDay || !it.IsFamily {
						t.Errorf("holiday: %+v", it)
					}
				case "Pasta":
					if it.Kind != "dinner" || !it.StartsAt.Equal(at(18, 30)) || it.IsCook != tc.cooks || it.Link == nil || it.Link.Module != "meals" {
						t.Errorf("dinner: %+v", it)
					}
				case "Late shift":
					if it.EndsAt == nil || !it.EndsAt.After(w.today.AddDays(1).Start(w.loc)) {
						t.Errorf("a shift past midnight keeps its end: %+v", it)
					}
				}
			}
		})
	}
}

// An event that began yesterday and runs into today is in today; one that
// ended at midnight is not.
func TestPersonDaySpanningMidnight(t *testing.T) {
	t.Parallel()
	w := newDayWorld(t, "America/New_York", 2026, time.June, 10, 8)
	me := w.people[0].ID
	w.event(t, "A", "everything", &me, "Overnight", w.today.AddDays(-1).At(w.loc, 22, 0), w.today.At(w.loc, 6, 0), false)
	w.event(t, "B", "everything", &me, "Ended at midnight", w.today.AddDays(-1).At(w.loc, 22, 0), w.today.Start(w.loc), false)
	day := w.get(t, w.env.AsParent(t), me)
	if !same(titles(day.Items), []string{"Overnight"}) {
		t.Fatalf("items %v", titles(day.Items))
	}
}

// What a reader may not see is absent, whatever the reader; a calendar that
// shows only its times is Busy with no link and an id that is not the entry's.
func TestPersonDayCutsByReader(t *testing.T) {
	t.Parallel()
	w := newDayWorld(t, "America/Chicago", 2026, time.June, 10, 8)
	var kid, parent store.Person
	for _, p := range w.people {
		if p.Role == "kid" && kid.ID == 0 {
			kid = p
		}
		if p.Role == "parent" && parent.ID == 0 {
			parent = p
		}
	}
	at := func(h int) time.Time { return w.today.At(w.loc, h, 0) }
	w.event(t, "Kid school", "everything", &kid.ID, "School play", at(9), at(10), false)
	w.event(t, "Kid private", "everything", &kid.ID, "Private thing", at(11), at(12), false)
	w.event(t, "Kid busy", "busy", &kid.ID, "Secret name", at(13), at(14), false)
	// Private is a calendar only parents see.
	id, err := store.QueryOne(t.Context(), w.env.DB, "feed", store.Value[int64], `SELECT id FROM calendar_feeds WHERE name = 'Kid private'`)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.env.DB.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "calendar.feed." + strconv.FormatInt(id, 10), Audience: store.AudienceParents}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		client *apitest.Client
		want   []string
		more   bool
	}{
		{"a parent", w.env.AsParent(t), []string{"School play", "Private thing", "Busy"}, false},
		{"the kid", w.env.AsPerson(t, kid.ID), []string{"School play", "Busy"}, true},
		{"the bare wall", w.env.AsDevice(t), []string{"School play", "Busy"}, true},
		{"a service token", w.env.AsService(t, "read"), []string{"School play", "Busy"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			day := w.get(t, tc.client, kid.ID)
			if !same(titles(day.Items), tc.want) || day.IsMoreForParents != tc.more {
				t.Fatalf("items %v more %v, want %v %v", titles(day.Items), day.IsMoreForParents, tc.want, tc.more)
			}
			for _, it := range day.Items {
				if it.Title == "Busy" && (it.Link != nil || it.FeedName != "Busy" || it.ID == "" || len(it.ID) > 20 || it.ID != "hidden-"+w.today.String()+"-1") {
					t.Errorf("a busy item names its entry: %+v", it)
				}
				if it.Title == "School play" && it.Link == nil {
					t.Errorf("a shown event has a link: %+v", it)
				}
			}
		})
	}
}

// An unknown person is 404.
func TestPersonDayUnknownPerson(t *testing.T) {
	t.Parallel()
	w := newDayWorld(t, "America/Chicago", 2026, time.June, 10, 8)
	resp := apitest.Do(t, w.env.AsParent(t), http.MethodGet, "/api/v1/today/day?personId=99999", nil)
	apitest.WantStatus(t, resp, http.StatusNotFound)
}
