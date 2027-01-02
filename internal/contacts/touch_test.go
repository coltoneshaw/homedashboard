package contacts_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The world's today is Wednesday 2027-03-10, so this week starts Monday
// 2027-03-08 and the first of the 26 weeks on 2026-09-14.
const (
	firstWeek = "2026-09-14"
	thisWeek  = "2027-03-08"
)

// touchOf is a contact's touch part as the parent reads it by GET.
func (w *world) touchOf(t *testing.T, one string) *wire.PeopleTouch {
	t.Helper()
	resp := apitest.Do(t, w.parent(), http.MethodGet, one, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.PeopleContact](t, resp)
	if got.Touch == nil {
		t.Fatalf("GET %s: no touch part for a parent", one)
	}
	return got.Touch
}

// log logs a call or a visit as the parent and says what came back.
func (w *world) log(t *testing.T, one, kind, day string) wire.PeopleContact {
	t.Helper()
	in := wire.PeopleTouchInput{Kind: kind}
	if day != "" {
		in.Day = &day
	}
	resp := apitest.Do(t, w.parent(), http.MethodPost, one+"/touches", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.PeopleContact](t, resp)
}

// Every route, for every kind of reader: the touch part goes to a parent
// signed in as a person, by GET /contacts/{id} and the answers of their
// writes, and to nobody else. Its writes refuse everyone else, a token of
// any scope too.
func TestTheTouchGoesToAParentAlone(t *testing.T) {
	t.Parallel()
	for _, r := range []struct {
		name     string
		as       func(w *world) *apitest.Client
		isParent bool
	}{
		{"parent", func(w *world) *apitest.Client { return w.parent() }, true},
		{"admin token", func(w *world) *apitest.Client { return w.readers["admin token"] }, false},
		{"kid", func(w *world) *apitest.Client { return w.readers["kid"] }, false},
		{"bare wall", func(w *world) *apitest.Client { return w.readers["bare wall"] }, false},
		{"kid locked wall", func(w *world) *apitest.Client { return w.ts.AsLockedWall(t) }, false},
		{"read token", func(w *world) *apitest.Client { return w.readers["read token"] }, false},
		{"write token", func(w *world) *apitest.Client { return w.readers["write token"] }, false},
	} {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			w, one := withRose(t)
			seeded := w.log(t, one, "call", "2027-02-17").Touch.Log[0].ID
			c := r.as(w)
			for _, s := range []struct {
				method, path string
				body         any
				ok           int
				isWrite      bool
			}{
				{http.MethodGet, "/api/v1/contacts", nil, http.StatusOK, false},
				{http.MethodGet, one, nil, http.StatusOK, false},
				{http.MethodPatch, one, wire.PeopleContactChange{EveryWeeks: ptr(4)}, http.StatusOK, true},
				{http.MethodPatch, one, wire.PeopleContactChange{ClearEveryWeeks: true}, http.StatusOK, true},
				{http.MethodPost, one + "/touches", wire.PeopleTouchInput{Kind: "visit"}, http.StatusCreated, true},
				{http.MethodDelete, fmt.Sprintf("%s/touches/%d", one, seeded), nil, http.StatusOK, true},
			} {
				resp := apitest.Do(t, c, s.method, s.path, s.body)
				status, body := resp.StatusCode, rawBody(t, resp)
				what := s.method + " " + s.path
				switch {
				case s.isWrite && !r.isParent:
					if status < 400 {
						t.Errorf("%s answered %d, want a refusal", what, status)
					}
				case status != s.ok:
					t.Errorf("%s answered %d, want %d: %s", what, status, s.ok, body)
				}
				wantsTouch := r.isParent && s.path != "/api/v1/contacts"
				if got := strings.Contains(body, `"touch"`); got != wantsTouch {
					t.Errorf("%s: touch key %v, want %v: %s", what, got, wantsTouch, body)
				}
				if !r.isParent && strings.Contains(body, "2027-02-17") {
					t.Errorf("%s holds the logged day: %s", what, body)
				}
			}
		})
	}
	// A token sending its other fields on PATCH is not refused for the
	// rhythm it did not send.
	w, one := withRose(t)
	apitest.WantStatus(t, apitest.Do(t, w.readers["admin token"], http.MethodPatch, one,
		wire.PeopleContactChange{Likes: ptr("Tea")}), http.StatusOK)
}

// The marks, the last days and isLate follow the calls and visits, counted
// from the server's today in Monday weeks.
func TestTheMarksAndLateness(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		everyWeeks *int
		logs       [][2]string
		late       bool
		called     string
		saw        string
		marked     []int
	}{
		{"nothing at all", nil, nil, false, "", "", nil},
		{"a rhythm and nothing logged is late", ptr(4), nil, true, "", "", nil},
		{"no rhythm is never late", nil, [][2]string{{"call", "2025-01-02"}}, false, "2025-01-02", "", nil},
		{"a call 28 days ago keeps a 4 week rhythm", ptr(4), [][2]string{{"call", "2027-02-10"}}, false, "2027-02-10", "", []int{21}},
		{"a call 29 days ago is late", ptr(4), [][2]string{{"call", "2027-02-09"}}, true, "2027-02-09", "", []int{21}},
		{
			"a newer visit counts as much as a call", ptr(2),
			[][2]string{{"call", "2027-01-05"}, {"visit", "2027-03-01"}},
			false, "2027-01-05", "2027-03-01",
			[]int{16, 24},
		},
		{
			"today and the first week are marked, the week before is not", ptr(1),
			[][2]string{{"call", "2026-09-13"}, {"visit", firstWeek}, {"call", "2027-03-10"}},
			false, "2027-03-10", firstWeek,
			[]int{0, 25},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			one := fmt.Sprintf("/api/v1/contacts/%d", w.add(t, wire.PeopleContactInput{Name: "Rose"}).ID)
			if tc.everyWeeks != nil {
				apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPatch, one,
					wire.PeopleContactChange{EveryWeeks: tc.everyWeeks}), http.StatusOK)
			}
			for _, l := range tc.logs {
				w.log(t, one, l[0], l[1])
			}
			got := w.touchOf(t, one)
			if len(got.Weeks) != 26 || got.Weeks[0].Start != firstWeek || got.Weeks[25].Start != thisWeek {
				t.Fatalf("weeks %+v, want 26 from %s to %s", got.Weeks, firstWeek, thisWeek)
			}
			var marked []int
			for i, wk := range got.Weeks {
				if wk.IsTouched {
					marked = append(marked, i)
				}
			}
			if !slices.Equal(marked, tc.marked) {
				t.Errorf("marked weeks %v, want %v", marked, tc.marked)
			}
			if got.IsLate != tc.late || orEmpty(got.LastCalled) != tc.called || orEmpty(got.LastSaw) != tc.saw {
				t.Errorf("late %v called %q saw %q, want %v %q %q",
					got.IsLate, orEmpty(got.LastCalled), orEmpty(got.LastSaw), tc.late, tc.called, tc.saw)
			}
			if fmt.Sprint(got.EveryWeeks != nil) != fmt.Sprint(tc.everyWeeks != nil) {
				t.Errorf("everyWeeks %v, want %v", got.EveryWeeks, tc.everyWeeks)
			}
		})
	}
}

// A call or visit is logged for today by default, never for a day to come
// or more than five years back, and taken back only from its own contact.
func TestTheTouchMustMakeSense(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := fmt.Sprintf("/api/v1/contacts/%d", w.add(t, wire.PeopleContactInput{Name: "Rose"}).ID)
	ray := fmt.Sprintf("/api/v1/contacts/%d", w.add(t, wire.PeopleContactInput{Name: "Ray"}).ID)
	got := w.log(t, rose, "call", "")
	if e := got.Touch.Log[0]; e.Day != "2027-03-10" || e.By == nil || *e.By != w.ts.Person(t, "Alex").ID {
		t.Errorf("a call with no day: %+v, want today by Alex", e)
	}
	w.log(t, rose, "visit", "2022-03-10")
	for _, tc := range []struct {
		name         string
		method, path string
		body         any
		status       int
	}{
		{"tomorrow", http.MethodPost, rose + "/touches", wire.PeopleTouchInput{Kind: "call", Day: ptr("2027-03-11")}, 422},
		{"a day past five years", http.MethodPost, rose + "/touches", wire.PeopleTouchInput{Kind: "call", Day: ptr("2022-03-09")}, 422},
		{"a kind not on the list", http.MethodPost, rose + "/touches", map[string]any{"kind": "letter"}, 422},
		{"no such contact", http.MethodPost, "/api/v1/contacts/999999/touches", wire.PeopleTouchInput{Kind: "call"}, 404},
		{"another contact's call", http.MethodDelete, fmt.Sprintf("%s/touches/%d", ray, got.Touch.Log[0].ID), nil, 404},
		{"everyWeeks and its clear flag", http.MethodPatch, rose, wire.PeopleContactChange{EveryWeeks: ptr(2), ClearEveryWeeks: true}, 422},
		{"everyWeeks of none", http.MethodPatch, rose, map[string]any{"everyWeeks": 0}, 422},
		{"everyWeeks past a year", http.MethodPatch, rose, map[string]any{"everyWeeks": 53}, 422},
	} {
		if resp := apitest.Do(t, w.parent(), tc.method, tc.path, tc.body); resp.StatusCode != tc.status {
			t.Errorf("%s: %d, want %d: %s", tc.name, resp.StatusCode, tc.status, rawBody(t, resp))
		}
	}
	touch := w.touchOf(t, rose)
	if len(touch.Log) != 2 || touch.Log[1].Day != "2022-03-10" {
		t.Errorf("log %+v, want today's call and the visit five years back", touch.Log)
	}
	// Set, then cleared: no rhythm, and never late.
	for _, ch := range []wire.PeopleContactChange{{EveryWeeks: ptr(3)}, {ClearEveryWeeks: true}} {
		apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPatch, rose, ch), http.StatusOK)
	}
	if touch := w.touchOf(t, rose); touch.EveryWeeks != nil || touch.IsLate {
		t.Errorf("after clearing: %+v", touch)
	}
	// Taken back, it is gone; removing the contact takes its log with it.
	resp := apitest.Do(t, w.parent(), http.MethodDelete, fmt.Sprintf("%s/touches/%d", rose, got.Touch.Log[0].ID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if left := apitest.Decode[wire.PeopleContact](t, resp).Touch.Log; len(left) != 1 || left[0].Kind != "visit" {
		t.Errorf("after taking back the call: %+v", left)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodDelete, rose, nil), http.StatusNoContent)
}

// The wire carries the latest 50, newest first; the marks still see every
// day in the 26 weeks.
func TestTheLogKeepsTheLatest50(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	one := fmt.Sprintf("/api/v1/contacts/%d", w.add(t, wire.PeopleContactInput{Name: "Rose"}).ID)
	start := time.Date(2026, time.September, 14, 0, 0, 0, 0, time.UTC)
	for i := range 55 {
		w.log(t, one, "call", start.AddDate(0, 0, 3*i).Format(time.DateOnly))
	}
	got := w.touchOf(t, one)
	if len(got.Log) != 50 || got.Log[0].Day != start.AddDate(0, 0, 3*54).Format(time.DateOnly) ||
		got.Log[49].Day != start.AddDate(0, 0, 3*5).Format(time.DateOnly) {
		t.Errorf("log of %d from %s to %s, want the latest 50", len(got.Log), got.Log[0].Day, got.Log[len(got.Log)-1].Day)
	}
	if !got.Weeks[0].IsTouched {
		t.Error("the first week is not marked though its call is past the log's cap")
	}
}

// A call logged by a parent who is then removed stays, with by empty.
func TestByEmptiesWhenTheParentGoes(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	one := fmt.Sprintf("/api/v1/contacts/%d", w.add(t, wire.PeopleContactInput{Name: "Rose"}).ID)
	jo := w.ts.Person(t, "Jo").ID
	resp := apitest.Do(t, w.ts.AsPerson(t, jo), http.MethodPost, one+"/touches", wire.PeopleTouchInput{Kind: "visit"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	if e := apitest.Decode[wire.PeopleContact](t, resp).Touch.Log[0]; e.By == nil || *e.By != jo {
		t.Fatalf("by %v, want Jo", e.By)
	}
	if err := w.ts.DB.PersonDelete(t.Context(), jo, false); err != nil {
		t.Fatal(err)
	}
	if log := w.touchOf(t, one).Log; len(log) != 1 || log[0].By != nil {
		t.Errorf("after Jo is removed: %+v, want the visit with by empty", log)
	}
}

// A call and a visit are told with no body and said in Admin's log by the
// contact's name alone: no day, no kind in an event, nothing in the
// server's log, a notice, the list, the calendar or Today. Admin's log is
// for parents: a kid is refused it.
func TestTheTouchIsNeverLoggedOrTold(t *testing.T) {
	t.Parallel()
	var logged apitest.LogBuffer
	log := slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	ts := moduletest.New(t, apitest.WithLog(log))
	if err := ts.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	ts.Clock.Set(time.Date(2027, time.March, 10, 18, 0, 0, 0, time.UTC))
	parent := ts.AsPerson(t, ts.Person(t, "Alex").ID)
	published := ts.Published(t)
	const day = "2026-11-17"

	// The check finds the day it is shown: a planted line.
	log.Info("planted", "day", day)
	if !apitest.HoldsValue(logged.String(), day) {
		t.Fatal("the check did not find the day in a planted line")
	}
	before := len(logged.String())

	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/contacts", wire.PeopleContactInput{
		Name: "Rose", Dates: []wire.PeopleDateInput{birthday(3, 12, nil)},
	})
	apitest.WantStatus(t, resp, http.StatusCreated)
	one := fmt.Sprintf("/api/v1/contacts/%d", apitest.Decode[wire.PeopleContact](t, resp).ID)
	resp = apitest.Do(t, parent, http.MethodPost, one+"/touches", wire.PeopleTouchInput{Kind: "visit", Day: ptr(day)})
	apitest.WantStatus(t, resp, http.StatusCreated)
	visit := apitest.Decode[wire.PeopleContact](t, resp).Touch.Log[0].ID
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, one+"/touches",
		wire.PeopleTouchInput{Kind: "call", Day: ptr(day)}), http.StatusCreated)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPatch, one,
		wire.PeopleContactChange{EveryWeeks: ptr(4)}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, fmt.Sprintf("%s/touches/%d", one, visit), nil),
		http.StatusOK)
	// A refused day is not logged with its value either.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, one+"/touches",
		wire.PeopleTouchInput{Kind: "call", Day: ptr("2030-01-01")}), http.StatusUnprocessableEntity)

	read := func(path string) string {
		t.Helper()
		resp := apitest.Do(t, parent, http.MethodGet, path, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return rawBody(t, resp)
	}
	logs := read("/api/v1/logs")
	for _, line := range []string{"Rose: saw", "Rose: called", "Rose: saw, taken back"} {
		if !strings.Contains(logs, line) {
			t.Errorf("Admin's log has no line %q: %s", line, logs)
		}
	}
	if resp := apitest.Do(t, ts.AsPerson(t, ts.Person(t, "Fi").ID), http.MethodGet, "/api/v1/logs", nil); resp.StatusCode != http.StatusForbidden {
		t.Errorf("a kid reads Admin's log: %d", resp.StatusCode)
	}
	events := strings.Join(published(), "\n")
	if events == "" {
		t.Error("nothing was published: the writes should have been told")
	}
	for _, where := range []struct{ name, text string }{
		{"the server's log", logged.String()[before:]},
		{"GET /logs", logs},
		{"the events", events},
		{"GET /notices", read("/api/v1/notices")},
		{"GET /contacts", read("/api/v1/contacts")},
		{"the calendar", read("/api/v1/calendar/events?from=2026-11-01&to=2027-03-24")},
		{"Today", read(fmt.Sprintf("/api/v1/today/day?personId=%d", ts.Person(t, "Fi").ID))},
	} {
		for _, v := range []string{day, "2030-01-01", `"touch"`, `"visit"`, `"everyWeeks"`} {
			// Admin's log names its line's kind, "touch", to parents only.
			if v == `"touch"` && where.name == "GET /logs" {
				continue
			}
			if strings.Contains(where.text, v) {
				t.Errorf("%s holds %s", where.name, v)
			}
		}
	}
}

func orEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
