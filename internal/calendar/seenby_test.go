package calendar_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// An event's details say who may see it, from the rules on its calendar,
// and only to a reader who may read the event; it names only people in
// the family now.
func TestAnEventSaysWhoSeesIt(t *testing.T) {
	t.Parallel()
	readers := []string{"parent", "admin token", "Fi", "Wren", "bare wall", "locked wall", "read token", "write token"}
	everyoneReads := map[string]bool{}
	for _, r := range readers {
		everyoneReads[r] = true
	}
	parentsRead := map[string]bool{"parent": true, "admin token": true}
	for _, tc := range []struct {
		name string
		// setup makes the event's calendars and rules, and returns the
		// event to read.
		setup func(t *testing.T, w *leaveWorld) int64
		// reads is who may read the event; everyone else is answered 404.
		reads map[string]bool
		// want is what a reader who may read it is told: the audience and
		// the names of the people named.
		audience string
		named    []string
	}{
		{
			name: "a calendar for everyone",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				return w.event(t, w.feed(t, "Family", "everything", 0, false), "e", "Picnic", "", leaveNow, false)
			},
			reads: everyoneReads, audience: "everyone", named: []string{},
		},
		{
			name: "a calendar for the parents",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				f := w.feed(t, "Alex's", "everything", w.env.Person(t, "Alex").ID, false)
				w.only(t, f, wire.VisibilityInput{Audience: "parents"})
				return w.event(t, f, "e", "Dentist", "", leaveNow, false)
			},
			reads: parentsRead, audience: "parents", named: []string{},
		},
		{
			name: "a calendar for Fi",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				f := w.feed(t, "Fi's", "everything", w.env.Person(t, "Fi").ID, false)
				w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.env.Person(t, "Fi").ID}})
				return w.event(t, f, "e", "Swim", "", leaveNow, false)
			},
			reads:    map[string]bool{"parent": true, "admin token": true, "Fi": true},
			audience: "people", named: []string{"Fi"},
		},
		{
			name: "a calendar for both kids",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				f := w.feed(t, "Kids", "everything", 0, false)
				w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.env.Person(t, "Wren").ID, w.env.Person(t, "Fi").ID}})
				return w.event(t, f, "e", "Camp", "", leaveNow, false)
			},
			reads:    map[string]bool{"parent": true, "admin token": true, "Fi": true, "Wren": true},
			audience: "people", named: []string{"Fi", "Wren"},
		},
		{
			name: "a calendar for both kids, one of whom has left",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				f := w.feed(t, "Kids", "everything", 0, false)
				w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.env.Person(t, "Fi").ID, w.env.Person(t, "Wren").ID}})
				w.exec(t, `UPDATE people SET active = FALSE WHERE id = $1`, w.env.Person(t, "Wren").ID)
				return w.event(t, f, "e", "Camp", "", leaveNow, false)
			},
			reads:    map[string]bool{"parent": true, "admin token": true, "Fi": true},
			audience: "people", named: []string{"Fi"},
		},
		{
			name: "a calendar for a kid who has left",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				f := w.feed(t, "Wren's", "everything", 0, false)
				w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.env.Person(t, "Wren").ID}})
				w.exec(t, `UPDATE people SET active = FALSE WHERE id = $1`, w.env.Person(t, "Wren").ID)
				return w.event(t, f, "e", "Camp", "", leaveNow, false)
			},
			reads: parentsRead, audience: "parents", named: []string{},
		},
		{
			name: "every calendar locked to the parents, this one opened to everyone",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				f := w.feed(t, "Family", "everything", 0, false)
				w.only(t, f, wire.VisibilityInput{Audience: "everyone"})
				w.exec(t, `INSERT INTO visibility_rules (thing, audience, locked, updated_at)
					VALUES ('calendar.feeds', 'parents', TRUE, $1)`, leaveNow)
				return w.event(t, f, "e", "Picnic", "", leaveNow, false)
			},
			reads: parentsRead, audience: "parents", named: []string{},
		},
		{
			name: "a health calendar for everyone says who sees the entry",
			setup: func(t *testing.T, w *leaveWorld) int64 {
				return w.event(t, w.feed(t, "Health", "everything", 0, true), "e", "Check-up", "Clinic", leaveNow, false)
			},
			reads: everyoneReads, audience: "everyone", named: []string{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			id := tc.setup(t, w)
			for _, r := range readers {
				t.Run(r, func(t *testing.T) {
					resp := apitest.Do(t, w.as(t, r), http.MethodGet, fmt.Sprintf("/api/v1/calendar/events/%d", id), nil)
					if !tc.reads[r] {
						apitest.WantStatus(t, resp, http.StatusNotFound)
						return
					}
					apitest.WantStatus(t, resp, http.StatusOK)
					got := apitest.Decode[wire.CalendarEventDetail](t, resp).SeenBy
					if got.Audience != tc.audience || !slices.Equal(got.PersonIDs, w.ids(t, tc.named...)) {
						t.Fatalf("seen by %+v, want %s %v", got, tc.audience, tc.named)
					}
				})
			}
		})
	}
}

// The same event on two calendars is seen by the widest of the copies the
// reader was given, and never by a copy they were not.
func TestAMergedEventIsSeenByTheWidestCopyTheReaderHas(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		reader string
		// rules are the two copies' calendars: "everyone", "parents" or a
		// kid's name.
		first, second string
		// ask is which copy is asked for, 0 or 1: one the reader may read.
		ask      int
		audience string
		named    []string
	}{
		{"open and Fi's, as a parent", "parent", "everyone", "Fi", 1, "everyone", []string{}},
		{"open and Fi's, as the wall", "bare wall", "everyone", "Fi", 0, "everyone", []string{}},
		{"Fi's and Wren's, as a parent", "parent", "Fi", "Wren", 1, "people", []string{"Fi", "Wren"}},
		{"Fi's and Wren's, as Fi", "Fi", "Fi", "Wren", 0, "people", []string{"Fi"}},
		{"the parents' and Fi's, as a parent", "parent", "parents", "Fi", 0, "people", []string{"Fi"}},
		{"the parents' and Fi's, as Fi", "Fi", "parents", "Fi", 1, "people", []string{"Fi"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			copies := make([]int64, 0, 2)
			for i, rule := range []string{tc.first, tc.second} {
				f := w.feed(t, fmt.Sprintf("Calendar %d", i), "everything", 0, false)
				switch rule {
				case "everyone":
				case "parents":
					w.only(t, f, wire.VisibilityInput{Audience: "parents"})
				default:
					w.only(t, f, wire.VisibilityInput{Audience: "people", PersonIDs: w.ids(t, rule)})
				}
				copies = append(copies, w.event(t, f, "e", "Soccer practice", "", leaveNow.Add(time.Hour), false))
			}
			id := copies[tc.ask]
			resp := apitest.Do(t, w.as(t, tc.reader), http.MethodGet, fmt.Sprintf("/api/v1/calendar/events/%d", id), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.CalendarEventDetail](t, resp)
			if got.SeenBy.Audience != tc.audience || !slices.Equal(got.SeenBy.PersonIDs, w.ids(t, tc.named...)) {
				t.Fatalf("seen by %+v, want %s %v (copies %d)", got.SeenBy, tc.audience, tc.named, len(got.Event.Sources))
			}
		})
	}
}
