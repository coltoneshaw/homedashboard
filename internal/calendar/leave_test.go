package calendar_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// leaveWorld is one test's household for the time-to-leave alert: its zone
// is Chicago, its clock stands at now, and Alex has connected Google.
type leaveWorld struct {
	env     *apitest.Env
	account int64
}

func newLeaveWorld(t *testing.T, now time.Time) *leaveWorld {
	t.Helper()
	env := moduletest.New(t)
	err := env.DB.InTx(t.Context(), func(tx store.Tx) error {
		return env.DB.SettingsSetTimezoneTx(t.Context(), tx, "America/Chicago")
	})
	if err != nil {
		t.Fatal(err)
	}
	env.Clock.Set(now)
	account, err := store.QueryOne(t.Context(), env.DB, "test account", store.Value[int64], `
		INSERT INTO integration_accounts
			(integration_key, person_id, refresh_token_sealed, scopes, authorized_at, failure, created_at, updated_at)
		VALUES ($1, $2, 'sealed', '', $3, '', $3, $3) RETURNING id`, calendar.Google, env.Person(t, "Alex").ID, now)
	if err != nil {
		t.Fatal(err)
	}
	return &leaveWorld{env: env, account: account}
}

// feed adds a calendar on the wall, read through Alex's connection just
// now: shows is everything or busy, person is whose it is (0 for the
// family's).
func (w *leaveWorld) feed(t *testing.T, name, shows string, person int64, health bool) int64 {
	t.Helper()
	var owner *int64
	if person != 0 {
		owner = &person
	}
	id, err := store.QueryOne(t.Context(), w.env.DB, "test feed", store.Value[int64], `
		INSERT INTO calendar_feeds
			(outside_ref, name, shows, can_write, person_id, is_health, account_id, pulled_at, filled_at, created_at, updated_at)
		VALUES ($1, $1, $2, FALSE, $3, $4, $5, $6, $6, $6, $6) RETURNING id`,
		name, shows, owner, health, w.account, w.env.Clock.Now())
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// event adds an event of an hour to a feed.
func (w *leaveWorld) event(t *testing.T, feedID int64, ref, title, place string, start time.Time, allDay bool) int64 {
	t.Helper()
	id, err := store.QueryOne(t.Context(), w.env.DB, "test event", store.Value[int64], `
		INSERT INTO calendar_events (feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at,
			location, notes, link, guests)
		VALUES ($1, $2, 'e', $3, $4, $5, $6, $7, $7, $8, '', '', '[]') RETURNING id`,
		feedID, ref, title, start, start.Add(time.Hour), allDay, w.env.Clock.Now(), place)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// exec runs a change to the calendar's tables, as a sync would.
func (w *leaveWorld) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if err := store.Exec(t.Context(), w.env.DB, "test change", sql, args...); err != nil {
		t.Fatal(err)
	}
}

// settings saves the calendar's settings as a parent does.
func (w *leaveWorld) settings(t *testing.T, raw string) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodPut, "/api/v1/modules/calendar/settings",
		wire.ModuleSettings{Settings: json.RawMessage(raw)}), http.StatusOK)
}

// only shows a feed to the people a rule names: "parents", or kids by id.
func (w *leaveWorld) only(t *testing.T, feedID int64, in wire.VisibilityInput) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodPut,
		fmt.Sprintf("/api/v1/visibility/calendar.feed.%d", feedID), in), http.StatusOK)
}

// run is one run of the job, through the registry as the worker runs it.
func (w *leaveWorld) run(t *testing.T) {
	t.Helper()
	for _, job := range w.env.Modules.Jobs() {
		if job.Name == calendar.LeaveNotice {
			if err := job.Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("the leave job is not among the registry's")
}

// restarted is the job as a server that has just started runs it: a new
// service over the same database.
func (w *leaveWorld) restarted() *calendar.Service {
	return calendar.New(home.Deps{DB: w.env.DB, Clock: w.env.Clock, Bus: w.env.Bus, Src: w.env.Src})
}

// leaves is what a reader is told of the alert.
func leaves(t *testing.T, c *apitest.Client) []wire.Notice {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []wire.Notice
	for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
		if n.Type == calendar.LeaveNotice {
			out = append(out, n)
		}
	}
	return out
}

// leaveLog is what a reader reads of the alert in a person's log.
func leaveLog(t *testing.T, c *apitest.Client, person int64) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", person), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []string
	for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
		if e.Module == calendar.ID {
			out = append(out, e.Title)
		}
	}
	return out
}

// dismiss takes the one alert that is up down, as a parent does with Got it.
func (w *leaveWorld) dismiss(t *testing.T) {
	t.Helper()
	up := leaves(t, w.env.AsParent(t))
	if len(up) != 1 {
		t.Fatalf("alerts up to dismiss: %+v", up)
	}
	apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodDelete,
		fmt.Sprintf("/api/v1/notices/%d", up[0].ID), nil), http.StatusNoContent)
}

// lockedWall is a wall a parent has locked and left, with nobody on it.
func lockedWall(t *testing.T, env *apitest.Env) *apitest.Client {
	t.Helper()
	wall := env.AsDevice(t)
	pin, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	by := wall.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, pin)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return wall
}

// ids are the ids of people by name, in the order given.
func (w *leaveWorld) ids(t *testing.T, names ...string) []int64 {
	t.Helper()
	out := make([]int64, 0, len(names))
	for _, n := range names {
		out = append(out, w.env.Person(t, n).ID)
	}
	return out
}

// as is a reader of the household by name.
func (w *leaveWorld) as(t *testing.T, reader string) *apitest.Client {
	t.Helper()
	switch reader {
	case "parent":
		return w.env.AsParent(t)
	case "admin token":
		return w.env.AsService(t, auth.ScopeAdmin)
	case "bare wall":
		return w.env.AsDevice(t)
	case "locked wall":
		return lockedWall(t, w.env)
	case "read token":
		return w.env.AsService(t, auth.ScopeRead)
	case "write token":
		return w.env.AsService(t, auth.ScopeWrite)
	default:
		return w.env.AsPerson(t, w.env.Person(t, reader).ID)
	}
}

var leaveNow = time.Date(2026, 12, 15, 14, 0, 0, 0, time.UTC) // 8:00 AM in Chicago

// The notice goes to exactly who may see the event, or fewer: everyone when
// the wall may see its calendar, the parents for any narrower calendar,
// nobody for a calendar that shows only its times. A reader who may not see
// the event reads neither its title nor its place, in the list or the log.
func TestTheLeaveAlertGoesOnlyToWhoSeesTheEvent(t *testing.T) {
	t.Parallel()
	const title, place = "Time to leave for Soccer practice", "Rec center, starts 8:20 am"
	readers := []string{"parent", "admin token", "Fi", "Wren", "bare wall", "locked wall", "read token", "write token"}
	for _, tc := range []struct {
		name  string
		shows string
		rule  func(t *testing.T, w *leaveWorld) *wire.VisibilityInput
		// told is who reads the alert; everyone else reads nothing of it.
		told map[string]bool
		// people is who the alert names, when it is for named people.
		people []string
	}{
		{
			name: "a calendar for everyone", shows: "everything",
			rule: func(*testing.T, *leaveWorld) *wire.VisibilityInput { return nil },
			told: map[string]bool{
				"parent": true, "admin token": true, "Fi": true, "Wren": true, "bare wall": true,
				"locked wall": true, "read token": true, "write token": true,
			},
		},
		{
			name: "a calendar for the parents", shows: "everything",
			rule: func(*testing.T, *leaveWorld) *wire.VisibilityInput { return &wire.VisibilityInput{Audience: "parents"} },
			told: map[string]bool{"parent": true, "admin token": true},
		},
		{
			name: "a calendar for Fi alone", shows: "everything",
			rule: func(t *testing.T, w *leaveWorld) *wire.VisibilityInput {
				return &wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.env.Person(t, "Fi").ID}}
			},
			told:   map[string]bool{"parent": true, "admin token": true, "Fi": true},
			people: []string{"Fi"},
		},
		{
			name: "a calendar for Fi and Wren", shows: "everything",
			rule: func(t *testing.T, w *leaveWorld) *wire.VisibilityInput {
				return &wire.VisibilityInput{Audience: "people", PersonIDs: w.ids(t, "Fi", "Wren")}
			},
			told:   map[string]bool{"parent": true, "admin token": true, "Fi": true, "Wren": true},
			people: []string{"Fi", "Wren"},
		},
		{
			name: "a calendar that shows only its times", shows: "busy",
			rule: func(*testing.T, *leaveWorld) *wire.VisibilityInput { return nil },
			told: map[string]bool{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			fi := w.env.Person(t, "Fi").ID
			f := w.feed(t, "Fi's", tc.shows, fi, false)
			if in := tc.rule(t, w); in != nil {
				w.only(t, f, *in)
			}
			w.event(t, f, "soccer", "Soccer practice", "Rec center", leaveNow.Add(20*time.Minute), false)
			w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
			w.run(t)
			for _, r := range readers {
				t.Run(r, func(t *testing.T) {
					c := w.as(t, r)
					got := leaves(t, c)
					logged := leaveLog(t, c, fi)
					// A notice for named people is in the person's log for
					// parents alone.
					if len(tc.people) > 0 && tc.told[r] && r != "parent" && r != "admin token" {
						logged = []string{title}
					}
					if !tc.told[r] {
						if len(got) != 0 || len(logged) != 0 {
							t.Fatalf("told what they may not see: %+v, log %v", got, logged)
						}
						return
					}
					if len(got) != 1 || got[0].Title != title || got[0].Detail != place || got[0].Level != "urgent" ||
						got[0].PersonID == nil || *got[0].PersonID != fi || got[0].ExpiresAt == nil ||
						!got[0].ExpiresAt.Equal(leaveNow.Add(20*time.Minute)) {
						t.Fatalf("the alert: %+v", got)
					}
					if len(logged) != 1 || logged[0] != title {
						t.Fatalf("the log: %v", logged)
					}
					if len(tc.people) > 0 && !slices.Equal(got[0].PersonIDs, w.ids(t, tc.people...)) && r != "bare wall" {
						t.Fatalf("names %v, want %v", got[0].PersonIDs, tc.people)
					}
				})
			}
		})
	}
}

// titles are the alert titles a parent reads, and the details beside them.
func titles(t *testing.T, w *leaveWorld) (out, details []string) {
	t.Helper()
	for _, n := range leaves(t, w.env.AsParent(t)) {
		out, details = append(out, n.Title), append(details, n.Detail)
	}
	return out, details
}

// Each alert is raised once for an event, before its start, and goes when
// the event does.
func TestTheLeaveAlertIsRaisedOnce(t *testing.T) {
	t.Parallel()
	const soccer, appointment = "Time to leave for Soccer practice", "Time to leave for Appointment"
	start := leaveNow.Add(20 * time.Minute)
	for _, tc := range []struct {
		name string
		// at is where the clock stands when the alert is turned on.
		at     time.Time
		allDay bool
		health bool
		place  string
		// before happens before the first run, then between it and the
		// second.
		before, then func(t *testing.T, w *leaveWorld, eventID, feedID int64)
		// first and second are the titles up after each run; detail is
		// what the last one up says.
		first, second []string
		detail        string
	}{
		{
			name: "more runs and a restart raise it once", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, _ int64) {
				w.run(t)
				if err := w.restarted().Leave(t.Context()); err != nil {
					t.Fatal(err)
				}
				if logged := leaveLog(t, w.env.AsParent(t), w.env.Person(t, "Fi").ID); len(logged) != 1 {
					t.Fatalf("logged %d times", len(logged))
				}
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "dismissed, it stays down", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, _ int64) {
				w.dismiss(t)
			},
			first: []string{soccer},
		},
		{
			name: "moved, it is raised again once", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, eventID, _ int64) {
				w.exec(t, `UPDATE calendar_events SET starts_at = starts_at + interval '5 minutes' WHERE id = $1`, eventID)
				w.run(t)
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:25 am",
		},
		{
			name: "removed before it starts, the alert goes", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, eventID, _ int64) {
				w.exec(t, `DELETE FROM calendar_events WHERE id = $1`, eventID)
			},
			first: []string{soccer},
		},
		{
			name: "hidden before it starts, the alert goes", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET shows = 'hidden' WHERE id = $1`, feedID)
			},
			first: []string{soccer},
		},
		{
			name: "shown only to the parents, it goes from everyone to them", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.only(t, feedID, wire.VisibilityInput{Audience: "parents"})
				w.run(t)
				if got := leaves(t, w.env.AsDevice(t)); len(got) != 0 {
					t.Fatalf("the wall still reads %+v", got)
				}
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "marked health while up, it says Appointment and no place", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET is_health = TRUE WHERE id = $1`, feedID)
			},
			first: []string{soccer}, second: []string{appointment}, detail: "Starts 8:20 am",
		},
		{
			name: "a health calendar says Appointment and no place", at: leaveNow, place: "Children's clinic", health: true,
			first: []string{appointment}, second: []string{appointment}, detail: "Starts 8:20 am",
		},
		{
			name: "dismissed, new words keep it down", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, eventID, _ int64) {
				w.dismiss(t)
				w.exec(t, `UPDATE calendar_events SET title = 'Swim class', location = 'Pool' WHERE id = $1`, eventID)
				w.run(t)
			},
			first: []string{soccer},
		},
		{
			name: "dismissed, a new start alerts again", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, eventID, _ int64) {
				w.dismiss(t)
				w.exec(t, `UPDATE calendar_events SET starts_at = starts_at + interval '5 minutes' WHERE id = $1`, eventID)
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:25 am",
		},
		{
			name: "hidden and shown again before it starts, it is raised again", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET shows = 'hidden' WHERE id = $1`, feedID)
				w.run(t)
				if got, _ := titles(t, w); len(got) != 0 {
					t.Fatalf("hidden, still up: %q", got)
				}
				w.exec(t, `UPDATE calendar_feeds SET shows = 'everything' WHERE id = $1`, feedID)
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "stale, then read again before it starts, it is raised again", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow.Add(-46*time.Minute))
				w.run(t)
				if got, _ := titles(t, w); len(got) != 0 {
					t.Fatalf("stale, still up: %q", got)
				}
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow)
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "dismissed, then stale and read again, it stays down", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.dismiss(t)
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow.Add(-46*time.Minute))
				w.run(t)
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow)
			},
			first: []string{soccer},
		},
		{
			name: "new words while up, it says them in place", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, eventID, _ int64) {
				w.exec(t, `UPDATE calendar_events SET title = 'Swim class', location = 'Pool' WHERE id = $1`, eventID)
				w.run(t)
				if logged := leaveLog(t, w.env.AsParent(t), w.env.Person(t, "Fi").ID); len(logged) != 1 {
					t.Fatalf("logged %d times: %v", len(logged), logged)
				}
			},
			first: []string{soccer}, second: []string{"Time to leave for Swim class"}, detail: "Pool, starts 8:20 am",
		},
		{
			name: "a calendar kept here, it alerts", at: leaveNow, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET account_id = NULL, pulled_at = NULL WHERE id = $1`, feedID)
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "a calendar kept here, all-day, never", at: leaveNow, allDay: true, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET account_id = NULL, pulled_at = NULL WHERE id = $1`, feedID)
			},
		},
		{
			name: "Google disconnected, what it kept never alerts", at: leaveNow, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET account_id = NULL WHERE id = $1`, feedID)
			},
		},
		{
			name: "disconnected while up, it goes", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET account_id = NULL WHERE id = $1`, feedID)
			},
			first: []string{soccer},
		},
		{
			name: "read 45 minutes ago, it alerts", at: leaveNow, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow.Add(-45*time.Minute))
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "not read for more than 45 minutes, never", at: leaveNow, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow.Add(-46*time.Minute))
			},
		},
		{
			name: "no longer read while up, it goes", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, feedID int64) {
				w.exec(t, `UPDATE calendar_feeds SET pulled_at = $2 WHERE id = $1`, feedID, leaveNow.Add(-46*time.Minute))
			},
			first: []string{soccer},
		},
		{
			name: "turned off, it goes", at: leaveNow, place: "Rec center",
			then: func(t *testing.T, w *leaveWorld, _, _ int64) {
				w.settings(t, `{"leaveAlert":false,"leaveMinutes":30}`)
			},
			first: []string{soccer},
		},
		{
			name: "it goes when the event starts", at: leaveNow, place: "Rec center",
			then:  func(t *testing.T, w *leaveWorld, _, _ int64) { w.env.Clock.Set(start.Add(time.Minute)) },
			first: []string{soccer},
		},
		{
			name: "too early, then due", at: start.Add(-31 * time.Minute), place: "Rec center",
			then:   func(t *testing.T, w *leaveWorld, _, _ int64) { w.env.Clock.Advance(time.Minute) },
			second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
		{
			name: "already started when it is turned on, never", at: start.Add(5 * time.Minute), place: "Rec center",
		},
		{name: "an all-day event, never", at: leaveNow, place: "Rec center", allDay: true},
		{name: "an event with no place, never", at: leaveNow},
		{
			name: "the person it is for has left, never", at: leaveNow, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, _ int64) {
				w.exec(t, `UPDATE people SET active = FALSE WHERE id = $1`, w.env.Person(t, "Fi").ID)
			},
		},
		{
			name: "the same event on two calendars, once", at: leaveNow, place: "Rec center",
			before: func(t *testing.T, w *leaveWorld, _, _ int64) {
				jo := w.feed(t, "Jo's", "everything", w.env.Person(t, "Jo").ID, false)
				w.event(t, jo, "soccer", "soccer  Practice", "", start, false)
			},
			first: []string{soccer}, second: []string{soccer}, detail: "Rec center, starts 8:20 am",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, tc.at)
			f := w.feed(t, "Fi's", "everything", w.env.Person(t, "Fi").ID, tc.health)
			id := w.event(t, f, "soccer", "Soccer practice", tc.place, start, tc.allDay)
			if tc.before != nil {
				tc.before(t, w, id, f)
			}
			w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
			w.run(t)
			if got, _ := titles(t, w); strings.Join(got, "|") != strings.Join(tc.first, "|") {
				t.Fatalf("after the first run: %q, want %q", got, tc.first)
			}
			if tc.then != nil {
				tc.then(t, w, id, f)
			}
			w.run(t)
			got, details := titles(t, w)
			if strings.Join(got, "|") != strings.Join(tc.second, "|") {
				t.Fatalf("after the second run: %q, want %q", got, tc.second)
			}
			if len(details) > 0 && details[len(details)-1] != tc.detail {
				t.Fatalf("it says %q, want %q", details[len(details)-1], tc.detail)
			}
		})
	}
}

// Runs at once, as several servers over one database would, raise one
// alert, then change it once, and fail none.
func TestLeaveRunsAtOnceRaiseAndChangeOne(t *testing.T) {
	t.Parallel()
	w := newLeaveWorld(t, leaveNow)
	f := w.feed(t, "Fi's", "everything", w.env.Person(t, "Fi").ID, false)
	id := w.event(t, f, "soccer", "Soccer practice", "Rec center", leaveNow.Add(20*time.Minute), false)
	w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
	atOnce := func() {
		t.Helper()
		const runs = 8
		var wg sync.WaitGroup
		errs := make(chan error, runs)
		ready := make(chan struct{})
		for range runs {
			s := w.restarted()
			wg.Go(func() {
				<-ready
				errs <- s.Leave(t.Context())
			})
		}
		close(ready)
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	atOnce()
	if got, _ := titles(t, w); len(got) != 1 {
		t.Fatalf("alerts up: %q", got)
	}
	w.exec(t, `UPDATE calendar_events SET title = 'Swim class' WHERE id = $1`, id)
	atOnce()
	if got, _ := titles(t, w); len(got) != 1 || got[0] != "Time to leave for Swim class" {
		t.Fatalf("alerts up after the change: %q", got)
	}
	if logged := leaveLog(t, w.env.AsParent(t), w.env.Person(t, "Fi").ID); len(logged) != 1 {
		t.Fatalf("logged %d times", len(logged))
	}
}

// The alert is due by the instant, and says its time on the household's
// clock, across a change of daylight time.
func TestTheLeaveAlertKeepsTimeAcrossDaylightChanges(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		start   time.Time
		minutes int
		detail  string
	}{
		// 8:00 AM CDT on the morning the clocks go forward at 2:00 AM.
		{"spring forward", time.Date(2026, 3, 8, 13, 0, 0, 0, time.UTC), 30, "Rec center, starts 8 am"},
		// 3:30 AM CDT, after the hour that was lost: the alert is at 1:30 AM CST.
		{"over the lost hour", time.Date(2026, 3, 8, 8, 30, 0, 0, time.UTC), 60, "Rec center, starts 3:30 am"},
		// 1:00 AM CST, the second one-o'clock of the night the clocks go back.
		{"fall back", time.Date(2026, 11, 1, 7, 0, 0, 0, time.UTC), 60, "Rec center, starts 1 am"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lead := time.Duration(tc.minutes) * time.Minute
			w := newLeaveWorld(t, tc.start.Add(-lead-time.Minute))
			f := w.feed(t, "Fi's", "everything", w.env.Person(t, "Fi").ID, false)
			w.event(t, f, "soccer", "Soccer practice", "Rec center", tc.start, false)
			w.settings(t, fmt.Sprintf(`{"leaveAlert":true,"leaveMinutes":%d}`, tc.minutes))
			w.run(t)
			if got, _ := titles(t, w); len(got) != 0 {
				t.Fatalf("a minute early: %q", got)
			}
			w.env.Clock.Advance(time.Minute)
			w.run(t)
			if got, details := titles(t, w); len(got) != 1 || details[0] != tc.detail {
				t.Fatalf("on time: %q %q, want %q", got, details, tc.detail)
			}
		})
	}
}

// What a calendar says is cleaned and cut to fit before it is put up, and
// the place is never written to the log.
func TestTheLeaveAlertCleansWhatTheCalendarSays(t *testing.T) {
	t.Parallel()
	w := newLeaveWorld(t, leaveNow)
	f := w.feed(t, "Fi's", "everything", w.env.Person(t, "Fi").ID, false)
	place := "\u202e12 Long\nRoad " + strings.Repeat("x", 400)
	w.event(t, f, "soccer", "Soccer\u200b\tpractice\r\n"+strings.Repeat("y", 250), place, leaveNow.Add(20*time.Minute), false)
	w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
	w.run(t)
	up := leaves(t, w.env.AsParent(t))
	if len(up) != 1 {
		t.Fatalf("alerts: %+v", up)
	}
	wantTitle := "Time to leave for Soccer practice " + strings.Repeat("y", 100-len("Soccer practice "))
	wantDetail := "12 Long Road " + strings.Repeat("x", 200-len("12 Long Road ")) + ", starts 8:20 am"
	if up[0].Title != wantTitle || up[0].Detail != wantDetail {
		t.Fatalf("the alert says %q / %q", up[0].Title, up[0].Detail)
	}
	resp := apitest.Do(t, w.env.AsParent(t), http.MethodGet, "/api/v1/logs?module=calendar&level=debug,info,warn,error", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "Said it is time to leave") || strings.Contains(string(raw), "Long Road") {
		t.Fatalf("the module's log: %s", raw)
	}
}

// Minutes outside 5 to 180 are put back to half an hour.
func TestLeaveMinutesStayInRange(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ in, want int }{{0, 30}, {4, 30}, {5, 5}, {45, 45}, {180, 180}, {181, 30}, {-10, 30}} {
		if got := (calendar.Settings{LeaveMinutes: tc.in}).Valid().LeaveMinutes; got != tc.want {
			t.Errorf("%d minutes: %d, want %d", tc.in, got, tc.want)
		}
	}
}

// A change of who the calendar is given to takes the alert from the people who
// no longer read it and raises it for the new ones, as one alert; people set
// inactive are not named, and when nobody active is left it is the parents'.
func TestTheLeaveAlertFollowsWhoTheCalendarIsGivenTo(t *testing.T) {
	t.Parallel()
	w := newLeaveWorld(t, leaveNow)
	fi := w.env.Person(t, "Fi").ID
	f := w.feed(t, "Fi's", "everything", fi, false)
	w.event(t, f, "soccer", "Soccer practice", "Rec center", leaveNow.Add(20*time.Minute), false)
	w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
	given := func(names ...string) {
		t.Helper()
		w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: w.ids(t, names...)})
		w.run(t)
	}
	reads := func(who string) int { t.Helper(); return len(leaves(t, w.as(t, who))) }
	check := func(label string, fiReads, wrenReads, wallReads, parentReads int) {
		t.Helper()
		got := [4]int{reads("Fi"), reads("Wren"), reads("bare wall"), reads("parent")}
		if want := [4]int{fiReads, wrenReads, wallReads, parentReads}; got != want {
			t.Fatalf("%s: Fi, Wren, wall, parent read %v, want %v", label, got, want)
		}
	}
	given("Fi")
	check("given to Fi", 1, 0, 0, 1)
	given("Fi", "Wren")
	check("given to Fi and Wren", 1, 1, 0, 1)
	given("Wren")
	check("given to Wren", 0, 1, 0, 1)
	// The one alert follows the event: it is not up twice.
	if got := leaves(t, w.env.AsParent(t)); len(got) != 1 || len(got[0].PersonIDs) != 1 {
		t.Fatalf("after the change a parent reads %+v", got)
	}
	// Wren is set inactive: nobody active is named, so only parents read it.
	w.exec(t, `UPDATE people SET active = false WHERE name = 'Wren'`)
	w.run(t)
	check("Wren inactive", 0, 0, 0, 1)
	if got := leaves(t, w.env.AsParent(t)); len(got) != 1 || len(got[0].PersonIDs) != 0 {
		t.Fatalf("a parent reads %+v", got)
	}
	// The calendar is opened to everyone: the wall reads it, and it names nobody.
	w.exec(t, `DELETE FROM visibility_rules`)
	w.run(t)
	check("opened to everyone", 1, 1, 1, 1)
}

// details is what a reader reads of every alert: titles and details together,
// so a place that leaks to a reader fails whatever notice it came in.
func details(t *testing.T, w *leaveWorld, reader string) []string {
	t.Helper()
	got := leaves(t, w.as(t, reader))
	out := make([]string, 0, len(got))
	for _, n := range got {
		out = append(out, n.Title+" | "+n.Detail)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// An alert a person gets is built from the copies of the event that person may
// read and no others: a place that is only on a copy they cannot read is never
// told to them, and two people on two calendars are never told each other's.
func TestTheLeaveAlertIsBuiltFromTheCopiesTheReaderMayRead(t *testing.T) {
	t.Parallel()
	start := leaveNow.Add(20 * time.Minute)
	for _, tc := range []struct {
		name string
		// build adds the copies and says who each is given to.
		build func(t *testing.T, w *leaveWorld)
		// reads is what each reader reads, whole; a place on a copy the
		// reader may not read is nowhere in it.
		reads map[string][]string
		// parent is how many alerts a parent reads.
		parent int
	}{
		{
			name: "the place is only on a parents-only copy",
			build: func(t *testing.T, w *leaveWorld) {
				fi := w.env.Person(t, "Fi").ID
				hidden := w.feed(t, "Parents'", "everything", 0, false)
				w.only(t, hidden, wire.VisibilityInput{Audience: "parents"})
				w.event(t, hidden, "d1", "Dentist", "12 Oak St", start, false)
				mine := w.feed(t, "Fi's", "everything", fi, false)
				w.only(t, mine, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
				w.event(t, mine, "d2", "Dentist", "", start, false)
			},
			// Fi's own read of her copy has no place, so she is told nothing.
			reads:  map[string][]string{"Fi": nil, "Wren": nil, "bare wall": nil},
			parent: 1,
		},
		{
			name: "a place on each of two copies, the parents' first",
			build: func(t *testing.T, w *leaveWorld) {
				fi := w.env.Person(t, "Fi").ID
				hidden := w.feed(t, "Parents'", "everything", 0, false)
				w.only(t, hidden, wire.VisibilityInput{Audience: "parents"})
				w.event(t, hidden, "d1", "Dentist", "12 Oak St", start, false)
				mine := w.feed(t, "Fi's", "everything", fi, false)
				w.only(t, mine, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}})
				w.event(t, mine, "d2", "Dentist", "Rec center", start, false)
			},
			reads:  map[string][]string{"Fi": {"Time to leave for Dentist | Rec center, starts 8:20 am"}, "Wren": nil, "bare wall": nil},
			parent: 2,
		},
		{
			name: "two kids with a calendar each",
			build: func(t *testing.T, w *leaveWorld) {
				for _, c := range []struct{ name, place string }{{"Fi", "Rec A"}, {"Wren", "Pool B"}} {
					id := w.env.Person(t, c.name).ID
					f := w.feed(t, c.name+"'s", "everything", id, false)
					w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{id}})
					w.event(t, f, "s-"+c.name, "Swim", c.place, start, false)
				}
			},
			reads: map[string][]string{
				"Fi":        {"Time to leave for Swim | Rec A, starts 8:20 am"},
				"Wren":      {"Time to leave for Swim | Pool B, starts 8:20 am"},
				"bare wall": nil,
			},
			// The parents' words are one of the two, so no third is raised.
			parent: 2,
		},
		{
			name: "one calendar given to two kids is one alert for both",
			build: func(t *testing.T, w *leaveWorld) {
				ids := w.ids(t, "Fi", "Wren")
				f := w.feed(t, "Kids'", "everything", 0, false)
				w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: ids})
				w.event(t, f, "s", "Swim", "Rec A", start, false)
			},
			reads: map[string][]string{
				"Fi":        {"Time to leave for Swim | Rec A, starts 8:20 am"},
				"Wren":      {"Time to leave for Swim | Rec A, starts 8:20 am"},
				"bare wall": nil,
			},
			parent: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			tc.build(t, w)
			w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
			w.run(t)
			for reader, want := range tc.reads {
				if got := details(t, w, reader); !slices.Equal(got, want) {
					t.Errorf("%s reads %q, want %q", reader, got, want)
				}
			}
			if got := details(t, w, "parent"); len(got) != tc.parent {
				t.Errorf("a parent reads %d alerts %q, want %d", len(got), got, tc.parent)
			}
			// Another run changes nothing: the same alerts, not more.
			w.run(t)
			if got := details(t, w, "parent"); len(got) != tc.parent {
				t.Errorf("after another run a parent reads %d, want %d", len(got), tc.parent)
			}
		})
	}
}

// A person removed between the raise and the next read is not told and not
// named; the other person's alert still says only what their calendar says.
func TestTheLeaveAlertDropsAPersonRemovedSinceItWasRaised(t *testing.T) {
	t.Parallel()
	w := newLeaveWorld(t, leaveNow)
	start := leaveNow.Add(20 * time.Minute)
	for _, c := range []struct{ name, place string }{{"Fi", "Rec A"}, {"Wren", "Pool B"}} {
		id := w.env.Person(t, c.name).ID
		f := w.feed(t, c.name+"'s", "everything", id, false)
		w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{id}})
		w.event(t, f, "s-"+c.name, "Swim", c.place, start, false)
	}
	w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
	w.run(t)
	w.exec(t, `UPDATE people SET active = false WHERE name = 'Wren'`)
	w.run(t)
	if got := details(t, w, "Fi"); !slices.Equal(got, []string{"Time to leave for Swim | Rec A, starts 8:20 am"}) {
		t.Errorf("Fi reads %q", got)
	}
	// What Wren read before is gone for them: nothing is up that names Wren.
	up, err := w.env.DB.NoticeList(t.Context(), store.NoticeReader{PersonID: w.env.Person(t, "Wren").ID})
	if err != nil || len(up) != 0 {
		t.Errorf("Wren's reader still reads %+v (err %v)", up, err)
	}
	for _, line := range details(t, w, "parent") {
		for _, n := range leaves(t, w.env.AsParent(t)) {
			if slices.Contains(n.PersonIDs, w.env.Person(t, "Wren").ID) {
				t.Fatalf("an alert names a person who has left: %+v (%s)", n, line)
			}
		}
	}
}

// What is recorded of an alert says what is up: when changing it fails, the
// next run changes it again, for the parents' alert and for named people's.
func TestAFailedChangeOfAnAlertIsTriedAgain(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		rule wire.VisibilityInput
		// reader reads the alert.
		reader string
	}{
		{"the parents' alert", wire.VisibilityInput{Audience: "parents"}, "parent"},
		{"an alert for named people", wire.VisibilityInput{Audience: "people"}, "Fi"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			fi := w.env.Person(t, "Fi").ID
			f := w.feed(t, "Fi's", "everything", fi, false)
			rule := tc.rule
			if rule.Audience == "people" {
				rule.PersonIDs = []int64{fi}
			}
			w.only(t, f, rule)
			id := w.event(t, f, "soccer", "Soccer practice", "Rec center", leaveNow.Add(20*time.Minute), false)
			w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
			w.run(t)
			// A change that cannot be said: the notice refuses its new title.
			w.exec(t, `ALTER TABLE notices ADD CONSTRAINT refuse_swim CHECK (title <> 'Time to leave for Swim class') NOT VALID`)
			w.exec(t, `UPDATE calendar_events SET title = 'Swim class' WHERE id = $1`, id)
			var failed error
			for _, job := range w.env.Modules.Jobs() {
				if job.Name == calendar.LeaveNotice {
					failed = job.Run(t.Context())
				}
			}
			if failed == nil {
				t.Fatal("the change was said when the notice refuses it")
			}
			w.exec(t, `ALTER TABLE notices DROP CONSTRAINT refuse_swim`)
			w.run(t)
			got := details(t, w, tc.reader)
			if len(got) != 1 || got[0] != "Time to leave for Swim class | Rec center, starts 8:20 am" {
				t.Fatalf("after the retry %s reads %q", tc.reader, got)
			}
		})
	}
}

// A raise that fails after the old notice was taken down leaves nothing up and
// nothing dismissed: the next run raises it, and it is never read as a
// dismissal by the person.
func TestAFailedRaiseAfterAClearIsRaisedAgain(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// then is who the calendar is given to after the first run.
		then wire.VisibilityInput
		// refuse is the audience the notices table refuses.
		refuse string
		// fi is whether Fi reads the alert in the end.
		fi bool
	}{
		{"from everyone to the parents", wire.VisibilityInput{Audience: "parents"}, "parents", false},
		{"from everyone to named people", wire.VisibilityInput{Audience: "people"}, "people", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			fi := w.env.Person(t, "Fi").ID
			f := w.feed(t, "Fi's", "everything", fi, false)
			w.event(t, f, "soccer", "Soccer practice", "Rec center", leaveNow.Add(20*time.Minute), false)
			w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
			w.run(t)
			if got := details(t, w, "bare wall"); len(got) != 1 {
				t.Fatalf("the wall reads %q before the change", got)
			}
			rule := tc.then
			if rule.Audience == "people" {
				rule.PersonIDs = []int64{fi}
			}
			w.only(t, f, rule)
			w.exec(t, `ALTER TABLE notices ADD CONSTRAINT refuse_audience CHECK (audience <> '`+tc.refuse+`') NOT VALID`)
			var failed error
			for _, job := range w.env.Modules.Jobs() {
				if job.Name == calendar.LeaveNotice {
					failed = job.Run(t.Context())
				}
			}
			if failed == nil {
				t.Fatal("the raise went through when the notice refuses it")
			}
			w.exec(t, `ALTER TABLE notices DROP CONSTRAINT refuse_audience`)
			w.run(t)
			const want = "Time to leave for Soccer practice | Rec center, starts 8:20 am"
			if got := details(t, w, "parent"); !slices.Equal(got, []string{want}) {
				t.Fatalf("a parent reads %q after the retry", got)
			}
			if got := details(t, w, "Fi"); tc.fi != (len(got) == 1) {
				t.Fatalf("Fi reads %q", got)
			}
			if got := details(t, w, "bare wall"); len(got) != 0 {
				t.Fatalf("the wall reads %q", got)
			}
		})
	}
}

// Three calendars that overlap: each group of people is told only what its own
// copies say, and a person who reads two copies is told the first copy's place,
// as their own read shows it.
func TestTheLeaveAlertForOverlappingCalendars(t *testing.T) {
	t.Parallel()
	w := newLeaveWorld(t, leaveNow)
	start := leaveNow.Add(20 * time.Minute)
	kit, err := w.env.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Kit", Initial: "K", Color: "#e8590c", Role: "kid", SortOrder: 8, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	fiWren := w.feed(t, "Fi and Wren's", "everything", 0, false)
	w.only(t, fiWren, wire.VisibilityInput{Audience: "people", PersonIDs: w.ids(t, "Fi", "Wren")})
	w.event(t, fiWren, "x", "Swim", "Place X", start, false)
	wrenKit := w.feed(t, "Wren and Kit's", "everything", 0, false)
	w.only(t, wrenKit, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.env.Person(t, "Wren").ID, kit.ID}})
	w.event(t, wrenKit, "y", "Swim", "Place Y", start, false)
	w.settings(t, `{"leaveAlert":true,"leaveMinutes":30}`)
	w.run(t)
	read := func(c *apitest.Client) []string {
		up := leaves(t, c)
		out := make([]string, 0, len(up))
		for i := range up {
			out = append(out, up[i].Detail)
		}
		return out
	}
	for name, tc := range map[string]struct {
		c    *apitest.Client
		want []string
	}{
		"Fi reads only X":                       {w.as(t, "Fi"), []string{"Place X, starts 8:20 am"}},
		"Kit reads only Y":                      {w.env.AsPerson(t, kit.ID), []string{"Place Y, starts 8:20 am"}},
		"Wren reads both, the first copy's one": {w.as(t, "Wren"), []string{"Place X, starts 8:20 am"}},
		"the wall reads none":                   {w.as(t, "bare wall"), nil},
	} {
		if got := read(tc.c); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
	// Three groups, three alerts; the parents' words are the one Wren reads.
	if got := read(w.as(t, "parent")); len(got) != 3 {
		t.Errorf("a parent reads %q, want three", got)
	}
}
