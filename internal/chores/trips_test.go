package chores_test

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const tripsPath = "/api/v1/chores/trips"

// trip adds a trip as the parent and answers it.
func (w *world) trip(t *testing.T, in wire.ChoreTripInput, status int) wire.ChoreTrip {
	t.Helper()
	if in.Jobs == nil {
		in.Jobs = []wire.ChoreTripJob{}
	}
	resp := apitest.Do(t, w.parent, http.MethodPost, tripsPath, in)
	apitest.WantStatus(t, resp, status)
	if status != http.StatusCreated {
		return wire.ChoreTrip{}
	}
	return apitest.Decode[wire.ChoreTrip](t, resp)
}

// away is a trip for one person between two days, with the jobs it names.
func away(who int64, first, last string, jobs ...wire.ChoreTripJob) wire.ChoreTripInput {
	return wire.ChoreTripInput{PersonID: &who, FirstDay: first, LastDay: last, Jobs: jobs}
}

func excuse(id int64) wire.ChoreTripJob { return wire.ChoreTripJob{JobID: id} }

func handTo(id, who int64) wire.ChoreTripJob { return wire.ChoreTripJob{JobID: id, StandInID: &who} }

func (w *world) todos(t *testing.T, c *apitest.Client, date string) []wire.Todo {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/todos?date="+date, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var out []wire.Todo
	for _, item := range apitest.Decode[wire.TodoList](t, resp).Items {
		if item.Source == "chore" {
			out = append(out, item)
		}
	}
	return out
}

func jobIDs(items []wire.ChoreItem) []int64 {
	out := make([]int64, 0, len(items))
	for i := range items {
		out = append(out, items[i].ID)
	}
	return out
}

func personJobs(b wire.ChoresBoard, who int64) []wire.ChoreItem {
	for i := range b.People {
		if b.People[i].PersonID == who {
			return b.People[i].Jobs
		}
	}
	return nil
}

func TestATripIsRefusedOrAccepted(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	fiJob := w.owned(t, w.fiID, "daily", 1)
	wrenJob := w.owned(t, w.wrenID, "daily", 1)
	family := wire.ChoreTripInput{FirstDay: "2026-12-20", LastDay: "2026-12-21", Jobs: []wire.ChoreTripJob{excuse(fiJob)}}
	gone, err := w.env.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Gone", Initial: "G", Color: "#aabbcc", Role: "kid", SortOrder: 90, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		in     wire.ChoreTripInput
		status int
	}{
		{"a stand-in who is inactive", away(w.fiID, "2027-01-05", "2027-01-06", handTo(fiJob, gone.ID)), http.StatusUnprocessableEntity},
		{"the days in order", away(w.fiID, "2026-12-16", "2026-12-18", excuse(fiJob)), http.StatusCreated},
		{"no jobs at all", away(w.fiID, "2026-12-30", "2026-12-31"), http.StatusCreated},
		{"a family trip names no jobs", family, http.StatusUnprocessableEntity},
		{"last day before the first", away(w.fiID, "2026-12-18", "2026-12-16"), http.StatusUnprocessableEntity},
		{"longer than 61 days", away(w.fiID, "2027-02-01", "2027-04-05"), http.StatusUnprocessableEntity},
		{"somebody else's job", away(w.fiID, "2027-01-05", "2027-01-06", excuse(wrenJob)), http.StatusUnprocessableEntity},
		{"a job that is not there", away(w.fiID, "2027-01-05", "2027-01-06", excuse(9999)), http.StatusUnprocessableEntity},
		{"the same job twice", away(w.fiID, "2027-01-05", "2027-01-06", excuse(fiJob), handTo(fiJob, w.wrenID)), http.StatusUnprocessableEntity},
		{"the traveler stands in for themselves", away(w.fiID, "2027-01-05", "2027-01-06", handTo(fiJob, w.fiID)), http.StatusUnprocessableEntity},
		{"a stand-in who is not in the family", away(w.fiID, "2027-01-05", "2027-01-06", handTo(fiJob, 9999)), http.StatusConflict},
		{"a traveler who is not in the family", away(9999, "2027-01-05", "2027-01-06"), http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w.trip(t, tt.in, tt.status)
		})
	}
}

func TestOnlyAParentMakesATrip(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	in := away(w.fiID, "2026-12-16", "2026-12-18")
	in.Jobs = []wire.ChoreTripJob{}
	tests := []struct {
		name   string
		client *apitest.Client
		want   int
	}{
		{"a parent", w.parent, http.StatusCreated},
		{"a kid", w.fi, http.StatusForbidden},
		{"the bare wall", w.env.AsDevice(t), http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodGet, tripsPath, nil), map[bool]int{true: http.StatusOK, false: http.StatusForbidden}[tt.want == http.StatusCreated])
			apitest.WantStatus(t, apitest.Do(t, tt.client, http.MethodPost, tripsPath, in), tt.want)
		})
	}
}

func TestTwoTripsForOnePersonCannotOverlap(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	first := w.trip(t, away(w.fiID, "2026-12-16", "2026-12-18"), http.StatusCreated)
	later := w.trip(t, away(w.fiID, "2026-12-20", "2026-12-22"), http.StatusCreated)
	w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-24", LastDay: "2026-12-26"}, http.StatusCreated)

	tests := []struct {
		name   string
		in     wire.ChoreTripInput
		status int
	}{
		{"inside", away(w.fiID, "2026-12-17", "2026-12-17"), http.StatusConflict},
		{"across the end", away(w.fiID, "2026-12-18", "2026-12-19"), http.StatusConflict},
		{"across the start", away(w.fiID, "2026-12-15", "2026-12-16"), http.StatusConflict},
		{"around", away(w.fiID, "2026-12-14", "2026-12-30"), http.StatusConflict},
		{"the day after", away(w.fiID, "2026-12-19", "2026-12-19"), http.StatusCreated},
		{"another person at the same time", away(w.wrenID, "2026-12-16", "2026-12-18"), http.StatusCreated},
		{"the family twice", wire.ChoreTripInput{FirstDay: "2026-12-25", LastDay: "2026-12-27"}, http.StatusConflict},
		{"a person inside a family trip", away(w.fiID, "2026-12-24", "2026-12-26"), http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, w.parent, http.MethodPost, tripsPath, withJobs(tt.in))
			apitest.WantStatus(t, resp, tt.status)
		})
	}

	t.Run("a refusal says why", func(t *testing.T) {
		resp := apitest.Do(t, w.parent, http.MethodPost, tripsPath, withJobs(away(w.fiID, "2026-12-17", "2026-12-17")))
		if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "They already have a trip in those days." {
			t.Fatalf("message = %q", msg)
		}
	})
	t.Run("a change into another trip", func(t *testing.T) {
		resp := apitest.Do(t, w.parent, http.MethodPut, tripsPath+"/"+strconv.FormatInt(later.ID, 10), withJobs(away(w.fiID, "2026-12-18", "2026-12-22")))
		apitest.WantStatus(t, resp, http.StatusConflict)
	})
	t.Run("a change that keeps its own days", func(t *testing.T) {
		in := away(w.fiID, "2026-12-16", "2026-12-17")
		in.Title = "Grandma's"
		resp := apitest.Do(t, w.parent, http.MethodPut, tripsPath+"/"+strconv.FormatInt(first.ID, 10), withJobs(in))
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := apitest.Decode[wire.ChoreTrip](t, resp); got.Title != "Grandma's" || got.LastDay != "2026-12-17" {
			t.Fatalf("trip = %+v", got)
		}
	})
	t.Run("a removed trip frees its days", func(t *testing.T) {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, tripsPath+"/"+strconv.FormatInt(later.ID, 10), nil), http.StatusNoContent)
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPost, tripsPath, withJobs(away(w.fiID, "2026-12-21", "2026-12-21"))), http.StatusCreated)
	})
}

func withJobs(in wire.ChoreTripInput) wire.ChoreTripInput {
	if in.Jobs == nil {
		in.Jobs = []wire.ChoreTripJob{}
	}
	return in
}

func TestAnExcusedJobIsNotDueAndCannotBeTicked(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 1)
	bins := w.owned(t, w.fiID, "weekly", 2)
	w.owned(t, w.wrenID, "daily", 1)
	// Fi is away Monday to Wednesday; the weekly job is not named, so it stays.
	w.trip(t, away(w.fiID, "2026-12-14", "2026-12-16", excuse(dogs)), http.StatusCreated)
	if events := w.published(); countOf(events, "chores.changed: chores,todos,calendar,people") != 1 {
		t.Fatalf("published %v", events)
	}

	board := w.board(t, w.fi, "")
	if got := jobIDs(personJobs(board, w.fiID)); !slices.Equal(got, []int64{bins}) {
		t.Fatalf("Fi's jobs while away = %v, want only %d", got, bins)
	}
	if got := w.todos(t, w.fi, monday); len(got) != 2 {
		t.Fatalf("todos = %+v, want the weekly job and Wren's", got)
	}
	resp := apitest.Do(t, w.parent, http.MethodPut, donePath(dogs, ""), nil)
	if msg := apitest.WantProblem(t, resp, http.StatusConflict); msg != "That job is excused that day." {
		t.Fatalf("message = %q", msg)
	}
	if w.balance(t) != 0 {
		t.Fatalf("nothing earned: %d", w.balance(t))
	}

	// Thursday: back, and the week so far counts only the days Fi was there.
	w.advance(t, 3*day)
	board = w.board(t, w.fi, "")
	if got := jobIDs(personJobs(board, w.fiID)); !slices.Equal(got, []int64{dogs, bins}) {
		t.Fatalf("Fi's jobs after = %v", got)
	}
	var fi wire.ChorePerson
	for _, p := range board.People {
		if p.PersonID == w.fiID {
			fi = p
		}
	}
	if fi.DueSoFar != 2 {
		t.Fatalf("due so far = %d, want Thursday's dogs and the weekly job", fi.DueSoFar)
	}
	tick(t, w.fi, dogs, "", nil, http.StatusOK)
}

func TestAFamilyTripExcusesEveryJobIncludingGrabs(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	own := w.owned(t, w.fiID, "daily", 1)
	grab := w.grab(t, "daily", 1)
	w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-14", LastDay: "2026-12-15", Title: "Lake house"}, http.StatusCreated)

	board := w.board(t, w.fi, "")
	if len(board.People) != 0 || len(board.Grabs) != 0 {
		t.Fatalf("nothing is due: %+v", board)
	}
	for _, id := range []int64{own, grab} {
		apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, donePath(id, ""), nil), http.StatusConflict)
	}
	w.advance(t, 2*day)
	if board = w.board(t, w.fi, ""); len(board.People) != 1 || len(board.Grabs) != 1 {
		t.Fatalf("back to normal: %+v", board)
	}
}

func TestAHandedJobEarnsInTheStandInsName(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 2)
	w.trip(t, away(w.fiID, "2026-12-14", "2026-12-15", handTo(dogs, w.wrenID)), http.StatusCreated)

	board := w.board(t, w.wren, "")
	items := personJobs(board, w.wrenID)
	if len(items) != 1 || items[0].ID != dogs || items[0].HandedFrom == nil || *items[0].HandedFrom != w.fiID {
		t.Fatalf("Wren's jobs = %+v", items)
	}
	if got := personJobs(board, w.fiID); len(got) != 0 {
		t.Fatalf("it left Fi's list: %+v", got)
	}
	todos := w.todos(t, w.wren, monday)
	if len(todos) != 1 || todos[0].PersonID != w.wrenID {
		t.Fatalf("the to-do list puts it under Wren: %+v", todos)
	}

	// The traveler cannot tick it from afar, and neither can a stranger.
	apitest.WantStatus(t, apitest.Do(t, w.fi, http.MethodPut, donePath(dogs, ""), nil), http.StatusForbidden)

	got := tick(t, w.wren, dogs, "", nil, http.StatusOK)
	if got.StarsAdded != 2 || got.Item.CreditID == nil || *got.Item.CreditID != w.wrenID || got.Item.HandedFrom == nil {
		t.Fatalf("tick = %+v", got)
	}
	earned, err := w.env.DB.StarsRecentEarns(t.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(earned) != 1 || earned[0].PersonID == nil || *earned[0].PersonID != w.wrenID {
		t.Fatalf("the stars are Wren's: %+v", earned)
	}
	if events := w.published(); countOf(events, "chores.ticked: chores,todos,stars,people") != 1 {
		t.Fatalf("published %v", events)
	}

	// Wren's number counts it; Fi's does not.
	board = w.board(t, w.wren, "")
	for _, p := range board.People {
		want := map[int64][2]int{w.wrenID: {1, 1}}[p.PersonID]
		if [2]int{p.DoneSoFar, p.DueSoFar} != want || (p.PersonID == w.wrenID) != (p.StarsThisWeek != nil && *p.StarsThisWeek == 2) {
			t.Fatalf("person %d = %+v", p.PersonID, p)
		}
	}

	// A parent ticking a handed job earns it for the stand-in too.
	w.advance(t, day)
	if got := tick(t, w.parent, dogs, "", nil, http.StatusOK); got.StarsAdded != 2 || *got.Item.CreditID != w.wrenID {
		t.Fatalf("a parent's tick = %+v", got)
	}
	// Un-ticking is the stand-in's or a parent's, not the traveler's.
	apitest.WantStatus(t, apitest.Do(t, w.fi, http.MethodDelete, donePath(dogs, ""), nil), http.StatusForbidden)
	untick(t, w.wren, dogs, "", http.StatusOK)
}

func TestAJobHandedToSomeoneWhoIsAwayIsExcused(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 1)
	w.trip(t, away(w.fiID, "2026-12-14", "2026-12-15", handTo(dogs, w.wrenID)), http.StatusCreated)
	w.trip(t, away(w.wrenID, "2026-12-15", "2026-12-15"), http.StatusCreated)

	if got := w.todos(t, w.parent, monday); len(got) != 1 || got[0].PersonID != w.wrenID {
		t.Fatalf("Monday it is Wren's: %+v", got)
	}
	if got := w.todos(t, w.parent, "2026-12-15"); len(got) != 0 {
		t.Fatalf("Tuesday both are away: %+v", got)
	}
}

func TestATripAcrossAMonday(t *testing.T) {
	t.Parallel()
	// Sunday 13th to Tuesday 15th: the weekly job's old week ends in it, and
	// the new one starts in it.
	tests := []struct {
		name string
		job  func(w *world, id int64) wire.ChoreTripJob
	}{
		{"excused", func(_ *world, id int64) wire.ChoreTripJob { return excuse(id) }},
		{"handed over", func(w *world, id int64) wire.ChoreTripJob { return handTo(id, w.wrenID) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			vacuum := w.owned(t, w.fiID, "weekly", 3)
			w.trip(t, away(w.fiID, "2026-12-13", "2026-12-15", tt.job(w, vacuum)), http.StatusCreated)

			// Monday: the new week has begun and Fi is still away.
			if got := personJobs(w.board(t, w.parent, ""), w.fiID); len(got) != 0 {
				t.Fatalf("Fi on Monday: %+v", got)
			}
			handed := tt.name == "handed over"
			if got := personJobs(w.board(t, w.parent, ""), w.wrenID); (len(got) == 1) != handed {
				t.Fatalf("Wren on Monday: %+v", got)
			}
			if handed {
				// Wren does it on Monday: that is the new week's tick.
				tick(t, w.wren, vacuum, "", nil, http.StatusOK)
			}
			// The Sunday before is the old week, and Fi was away then too:
			// nobody has it excused, Wren has it handed over.
			if got := w.todos(t, w.parent, "2026-12-13"); len(got) != map[bool]int{true: 1, false: 0}[handed] ||
				handed && got[0].PersonID != w.wrenID {
				t.Fatalf("Sunday: %+v", got)
			}

			// Wednesday: back. Handed over and done, it is done for Fi too.
			w.advance(t, 2*day)
			items := personJobs(w.board(t, w.parent, ""), w.fiID)
			if len(items) != 1 || items[0].IsDone != handed || items[0].HandedFrom != nil {
				t.Fatalf("Fi on Wednesday: %+v", items)
			}
			if handed && (items[0].CreditID == nil || *items[0].CreditID != w.wrenID) {
				t.Fatalf("Wren got the stars: %+v", items[0])
			}

			// Next Monday: a new week, open for Fi.
			w.advance(t, 5*day)
			if items = personJobs(w.board(t, w.parent, ""), w.fiID); len(items) != 1 || items[0].IsDone {
				t.Fatalf("next week: %+v", items)
			}
		})
	}
}

func TestATripIsOnTheCalendar(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.trip(t, away(w.fiID, "2026-12-16", "2026-12-18"), http.StatusCreated)
	w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-26", LastDay: "2026-12-26", Title: "Lake house"}, http.StatusCreated)
	if events := w.published(); countOf(events, "chores.changed: chores,todos,calendar,people") != 2 {
		t.Fatalf("published %v", events)
	}

	resp := apitest.Do(t, w.parent, http.MethodGet, "/api/v1/calendar/events?from=2026-12-14&to=2026-12-27", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var trips []wire.CalendarEvent
	for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
		if e.Kind == "travel" {
			trips = append(trips, e)
		}
	}
	if len(trips) != 2 {
		t.Fatalf("trips on the calendar: %+v", trips)
	}
	fi, family := trips[0], trips[1]
	if fi.Title != "Away" || !fi.IsAllDay || fi.IsFamily || !slices.Equal(fi.PersonIDs, []int64{w.fiID}) || fi.TimeLabel != "All day" || fi.StartLabel != "All day" {
		t.Fatalf("Fi's trip = %+v", fi)
	}
	// Three days, midnight to midnight where the household lives.
	if got := fi.End.Sub(fi.Start).Hours(); got != 72 {
		t.Fatalf("Fi's trip lasts %v hours", got)
	}
	if family.Title != "Lake house" || !family.IsFamily || len(family.PersonIDs) != 0 || family.EntryID != 0 || family.IsEditable {
		t.Fatalf("the family's trip = %+v", family)
	}

	// A week that holds none has none.
	resp = apitest.Do(t, w.parent, http.MethodGet, "/api/v1/calendar/events?from=2026-12-19&to=2026-12-25", nil)
	for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
		if e.Kind == "travel" {
			t.Fatalf("a trip outside the days: %+v", e)
		}
	}
}

func TestListingTripsStartsFromADay(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.trip(t, away(w.fiID, "2026-12-01", "2026-12-03"), http.StatusCreated)
	dogs := w.owned(t, w.fiID, "daily", 1)
	w.trip(t, away(w.fiID, "2026-12-20", "2026-12-22", handTo(dogs, w.wrenID)), http.StatusCreated)

	list := func(query string) []wire.ChoreTrip {
		resp := apitest.Do(t, w.parent, http.MethodGet, tripsPath+query, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.ChoreTrips](t, resp).Trips
	}
	if got := list(""); len(got) != 1 || got[0].FirstDay != "2026-12-20" || len(got[0].Jobs) != 1 ||
		got[0].Jobs[0].StandInID == nil || *got[0].Jobs[0].StandInID != w.wrenID {
		t.Fatalf("from today = %+v", got)
	}
	if got := list("?from=2026-12-02"); len(got) != 2 {
		t.Fatalf("from the 2nd = %+v", got)
	}
}

func TestRemovingATripAfterTheStandInTicked(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	dogs := w.owned(t, w.fiID, "daily", 2)
	made := w.trip(t, away(w.fiID, "2026-12-14", "2026-12-15", handTo(dogs, w.wrenID)), http.StatusCreated)
	tick(t, w.wren, dogs, "", nil, http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, tripsPath+"/"+strconv.FormatInt(made.ID, 10), nil), http.StatusNoContent)

	earned, err := w.env.DB.StarsRecentEarns(t.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(earned) != 1 || earned[0].PersonID == nil || *earned[0].PersonID != w.wrenID {
		t.Fatalf("the stars stay with Wren: %+v", earned)
	}
	// The job is Fi's again, and the tick is done: Fi cannot tick it twice.
	tests := []struct {
		name   string
		client *apitest.Client
		method string
		want   int
	}{
		{"the owner ticks again", w.fi, http.MethodPut, http.StatusConflict},
		{"the owner un-ticks", w.fi, http.MethodDelete, http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, tt.client, tt.method, donePath(dogs, ""), nil)
			if tt.want == http.StatusConflict {
				// Ticking an already done job answers as it is, with no new stars.
				apitest.WantStatus(t, resp, http.StatusOK)
				if got := apitest.Decode[wire.ChoreTickResult](t, resp); got.StarsAdded != 0 {
					t.Fatalf("a second tick paid again: %+v", got)
				}
				return
			}
			apitest.WantStatus(t, resp, tt.want)
		})
	}
	if again, err := w.env.DB.StarsRecentEarns(t.Context(), 10); err != nil || len(again) != 1 {
		t.Fatalf("earns after: %+v %v", again, err)
	}
	untick(t, w.wren, dogs, "", http.StatusOK)
}

func TestAWeeklyJobTheStandInTickedCountsForThem(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	vacuum := w.owned(t, w.fiID, "weekly", 3)
	w.trip(t, away(w.fiID, "2026-12-14", "2026-12-15", handTo(vacuum, w.wrenID)), http.StatusCreated)
	tick(t, w.wren, vacuum, "", nil, http.StatusOK)

	// Thursday: the trip ended on Tuesday, the job is Fi's again.
	w.advance(t, 3*day)
	for _, p := range w.board(t, w.parent, "").People {
		want := map[int64][2]int{w.wrenID: {1, 1}}[p.PersonID]
		if [2]int{p.DoneSoFar, p.DueSoFar} != want {
			t.Fatalf("person %d done/due = %d/%d, want %v", p.PersonID, p.DoneSoFar, p.DueSoFar, want)
		}
	}
}
