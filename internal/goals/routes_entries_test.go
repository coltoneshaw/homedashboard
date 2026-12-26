package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// logBody is a body for logging an entry: a tick on a track, today.
func logBody(trackID int64) wire.GoalEntryLog {
	return wire.GoalEntryLog{TrackID: trackID, ValueMilli: 1000}
}

// send sends a write as the client.
func send(t *testing.T, c *apitest.Client, method, path string, body any) *http.Response {
	t.Helper()
	return apitest.Do(t, c, method, path, body)
}

func TestLogEntryRefusals(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	other := goals.AHabit(t, w.db, goals.ForEach(w.wren))
	steps := goals.AChecklist(t, w.db)
	fiTrack, wrenTrack := habit.Tracks[0].ID, habit.Tracks[1].ID
	path := func(g goals.MadeGoal) string { return fmt.Sprintf("/api/v1/goals/%d/entries", g.Goal.ID) }

	with := func(body wire.GoalEntryLog, change func(*wire.GoalEntryLog)) wire.GoalEntryLog {
		change(&body)
		return body
	}
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		path   string
		body   wire.GoalEntryLog
		status int
	}{
		{"a parent logs for a kid", func() *apitest.Client { return w.parent(t) }, path(habit), logBody(fiTrack), http.StatusOK},
		{"a kid logs their own", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, path(habit), logBody(fiTrack), http.StatusOK},
		{"a kid logs another's", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, path(habit), logBody(wrenTrack), http.StatusForbidden},
		{"the wall with nobody signed in", func() *apitest.Client { return w.wall(t) }, path(habit), logBody(fiTrack), http.StatusForbidden},
		{"a number of another goal", func() *apitest.Client { return w.parent(t) }, path(other), logBody(fiTrack), http.StatusUnprocessableEntity},
		{
			"a day that has not come", func() *apitest.Client { return w.parent(t) }, path(habit),
			with(logBody(fiTrack), func(b *wire.GoalEntryLog) { b.On = "2027-03-11" }), http.StatusUnprocessableEntity,
		},
		{
			"a day before the goal began", func() *apitest.Client { return w.parent(t) }, path(habit),
			with(logBody(fiTrack), func(b *wire.GoalEntryLog) { b.On = "2026-12-31" }), http.StatusUnprocessableEntity,
		},
		{
			"an empty amount", func() *apitest.Client { return w.parent(t) }, path(habit),
			with(logBody(fiTrack), func(b *wire.GoalEntryLog) { b.ValueMilli = 0 }), http.StatusUnprocessableEntity,
		},
		{
			"someone else's number", func() *apitest.Client { return w.parent(t) }, path(habit),
			with(logBody(fiTrack), func(b *wire.GoalEntryLog) { b.PersonID = &w.wren.ID }), http.StatusUnprocessableEntity,
		},
		{
			"a note that is too long", func() *apitest.Client { return w.parent(t) }, path(habit),
			with(logBody(fiTrack), func(b *wire.GoalEntryLog) { b.Note = string(make([]byte, 201)) }), http.StatusUnprocessableEntity,
		},
		{
			"a step on a goal without steps", func() *apitest.Client { return w.parent(t) }, path(habit),
			with(logBody(fiTrack), func(b *wire.GoalEntryLog) { b.StepID = &steps.Steps[0].ID }), http.StatusUnprocessableEntity,
		},
		{"no step on a list", func() *apitest.Client { return w.parent(t) }, path(steps), logBody(steps.Tracks[0].ID), http.StatusUnprocessableEntity},
		{
			"a step that is not a tick", func() *apitest.Client { return w.parent(t) }, path(steps),
			with(logBody(steps.Tracks[0].ID), func(b *wire.GoalEntryLog) { b.StepID, b.ValueMilli = &steps.Steps[0].ID, 500 }), http.StatusUnprocessableEntity,
		},
		{
			"a gate step ticked by a kid", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, path(steps),
			with(logBody(steps.Tracks[0].ID), func(b *wire.GoalEntryLog) { b.StepID = &steps.Steps[1].ID }), http.StatusForbidden,
		},
		{
			"a gate step ticked by a parent", func() *apitest.Client { return w.parent(t) }, path(steps),
			with(logBody(steps.Tracks[0].ID), func(b *wire.GoalEntryLog) { b.StepID = &steps.Steps[1].ID }), http.StatusOK,
		},
		{"a goal that is not there", func() *apitest.Client { return w.parent(t) }, "/api/v1/goals/99999/entries", logBody(fiTrack), http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := send(t, tc.client(), http.MethodPost, tc.path, tc.body)
			if resp.StatusCode != tc.status {
				apitest.WantStatus(t, resp, tc.status)
			}
		})
	}
}

func TestLogEntryWritesWhatItWasGiven(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.fi))
	house := goals.AHabit(t, w.db)
	published := w.env.Published(t)

	// A parent logs a past day for Fi: it is Fi's, and the parent is
	// who typed it in.
	body := logBody(habit.Tracks[0].ID)
	body.On, body.Note = "2027-03-08", "after school"
	resp := send(t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", habit.Goal.ID), body)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalEntry](t, resp)
	if got.On != "2027-03-08" || got.Note != "after school" || got.ValueMilli != 1000 || got.IsVoided || got.Origin != "hand" {
		t.Errorf("answered %+v", got)
	}
	if got.PersonID == nil || *got.PersonID != w.fi.ID {
		t.Errorf("personId is %v, want Fi's %d", got.PersonID, w.fi.ID)
	}
	if got.EnteredAt != w.env.Clock.Now().UTC().Format("2006-01-02T15:04:05Z07:00") {
		t.Errorf("enteredAt is %q, want the clock's now", got.EnteredAt)
	}
	if want := []string{"goals.entry.logged: goals,todos,people", "log.added: log"}; !slices.Equal(published(), want) {
		t.Errorf("published %q, want %q", published(), want)
	}

	// It is on the goal's list, on today by default for the household.
	resp = send(t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", house.Goal.ID), logBody(house.Tracks[0].ID))
	apitest.WantStatus(t, resp, http.StatusOK)
	if e := apitest.Decode[wire.GoalEntry](t, resp); e.On != "2027-03-10" || e.PersonID != nil {
		t.Errorf("a household entry is on %q for %v, want today for nobody", e.On, e.PersonID)
	}
	list := read[wire.GoalEntryList](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d/entries?from=2027-03-01&to=2027-03-10", habit.Goal.ID))
	if len(list.Entries) != 1 || list.Entries[0].ID != got.ID {
		t.Errorf("the goal lists %+v, want the one entry", list.Entries)
	}
}

func TestLogStepTwiceIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	steps := goals.AChecklist(t, w.db)
	body := logBody(steps.Tracks[0].ID)
	body.StepID = &steps.Steps[0].ID
	path := fmt.Sprintf("/api/v1/goals/%d/entries", steps.Goal.ID)
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, path, body), http.StatusOK)
	if detail := apitest.WantProblem(t, send(t, w.parent(t), http.MethodPost, path, body), http.StatusConflict); detail == "" {
		t.Error("ticking a step twice was refused with no sentence")
	}
}

func TestVoidEntry(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	supported := goals.AHabit(t, w.db, goals.ForEach(w.fi), goals.SupportedBy(w.wren))
	house := goals.AHabit(t, w.db)
	tracks := append(slices.Clone(habit.Tracks), supported.Tracks...)
	onSupported := len(habit.Tracks)
	onHouse := len(tracks)
	tracks = append(tracks, house.Tracks...)
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		track  int
		status int
		by     *int64
		hidden bool // a household goal names nobody, so no one is told who voided
	}{
		{"a parent voids a kid's", func() *apitest.Client { return w.parent(t) }, 0, http.StatusOK, &w.alex.ID, false},
		{"a parent voids a household goal's, and the answer names nobody", func() *apitest.Client { return w.parent(t) }, onHouse, http.StatusOK, &w.alex.ID, true},
		{"a parent with no person, an admin token, voids a kid's", func() *apitest.Client { return w.env.AsService(t, "admin") }, 0, http.StatusOK, nil, false},
		{"a kid voids their own", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, 0, http.StatusOK, &w.fi.ID, false},
		{"a kid voids another's", func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, 0, http.StatusForbidden, nil, false},
		{"the wall with nobody signed in", func() *apitest.Client { return w.wall(t) }, 0, http.StatusForbidden, nil, false},
		{"a supporter voids an owner's", func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, onSupported, http.StatusForbidden, nil, false},
		{"a write token voids a kid's", func() *apitest.Client { return w.env.AsService(t, "write") }, 0, http.StatusForbidden, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := goals.Logged(t, w.db, tracks[tc.track], march10, *goals.Whole(1))
			path := fmt.Sprintf("/api/v1/goal-entries/%d", e.ID)
			resp := send(t, tc.client(), http.MethodDelete, path, nil)
			apitest.WantStatus(t, resp, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			if got := apitest.Decode[wire.GoalEntry](t, resp); got.ID != e.ID || !got.IsVoided {
				t.Errorf("answered %+v, want the entry voided", got)
			} else if want := tc.by; tc.hidden && got.VoidedByID != nil || !tc.hidden && !samePerson(got.VoidedByID, want) {
				t.Errorf("voidedById = %v, want %v (hidden: %v)", got.VoidedByID, want, tc.hidden)
			}
			if kept, err := goals.GetEntry(t.Context(), w.db, e.ID); err != nil || !samePerson(kept.VoidedByID, tc.by) {
				t.Errorf("stored voided by %v (%v), want %v", kept.VoidedByID, err, tc.by)
			}
			// Voiding again answers the same entry, still voided.
			again := send(t, tc.client(), http.MethodDelete, path, nil)
			apitest.WantStatus(t, again, http.StatusOK)
			if got := apitest.Decode[wire.GoalEntry](t, again); !got.IsVoided {
				t.Errorf("voided twice: %+v", got)
			}
		})
	}

	t.Run("an entry that is not there", func(t *testing.T) {
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodDelete, "/api/v1/goal-entries/99999", nil), http.StatusNotFound)
	})
}

func samePerson(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func TestVoidedByIsNullUntilAPersonVoids(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.fi))
	for _, tc := range []struct {
		name string
		by   *int64
		void bool
	}{
		{"not voided", nil, false},
		{"voided with nobody named, as before the column", nil, true},
		{"voided by a person", &w.wren.ID, true},
	} {
		e := goals.Logged(t, w.db, habit.Tracks[0], march10, *goals.Whole(1))
		if tc.void {
			if _, err := goals.VoidEntry(t.Context(), w.db, e.ID, march10.Start(time.UTC), tc.by); err != nil {
				t.Fatal(err)
			}
		}
		got, err := goals.GetEntry(t.Context(), w.db, e.ID)
		if err != nil || !samePerson(got.VoidedByID, tc.by) {
			t.Errorf("%s: voided by %v (%v), want %v", tc.name, got.VoidedByID, err, tc.by)
		}
	}
}

func TestVoidTakesAnEntryOutOfTheCount(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.fi))
	published := w.env.Published(t)
	parent := w.parent(t)
	logPath := fmt.Sprintf("/api/v1/goals/%d/entries", habit.Goal.ID)

	resp := send(t, parent, http.MethodPost, logPath, logBody(habit.Tracks[0].ID))
	apitest.WantStatus(t, resp, http.StatusOK)
	made := apitest.Decode[wire.GoalEntry](t, resp)
	count := func() string {
		g := read[wire.GoalDetail](t, parent, fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID))
		return g.Tracks[0].Standing
	}
	logged := count()
	if logged == "" {
		t.Fatal("after logging, the goal says nothing of where it stands")
	}
	apitest.WantStatus(t, send(t, parent, http.MethodDelete, fmt.Sprintf("/api/v1/goal-entries/%d", made.ID), nil), http.StatusOK)
	if got := count(); got == logged {
		t.Errorf("after voiding, the goal still stands at %q", got)
	}
	list := read[wire.GoalEntryList](t, parent, fmt.Sprintf("/api/v1/goals/%d/entries", habit.Goal.ID))
	if len(list.Entries) != 1 || !list.Entries[0].IsVoided {
		t.Errorf("the list holds %+v, want the one entry, voided", list.Entries)
	}
	if want := []string{"goals.entry.logged: goals,todos,people", "log.added: log", "goals.entry.voided: goals,todos,people"}; !slices.Equal(published(), want) {
		t.Errorf("published %q, want %q", published(), want)
	}
}

// TestLogEntryCreditsTheRightPerson holds whose an entry is when the
// reader sends a person, or none: a household entry credits nobody whoever
// is named, a shared number only one person may log is that person's, and a
// person who is not on the goal or on someone else's own number is refused.
func TestLogEntryCreditsTheRightPerson(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	household := goals.AHabit(t, w.db)
	soleShared := goals.AHabit(t, w.db, goals.SharedBy(w.fi))
	own := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	path := func(g goals.MadeGoal) string { return fmt.Sprintf("/api/v1/goals/%d/entries", g.Goal.ID) }
	named := func(g goals.MadeGoal, id int64) wire.GoalEntryLog {
		b := logBody(g.Tracks[0].ID)
		b.PersonID = &id
		return b
	}
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		goal   goals.MadeGoal
		body   wire.GoalEntryLog
		status int
		credit *int64 // who the entry is for, when taken
		by     int64  // who logged it, when taken
	}{
		{"household, a parent names a kid", func() *apitest.Client { return w.parent(t) }, household, named(household, w.fi.ID), http.StatusOK, nil, w.alex.ID},
		{"household, a kid names themselves", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, household, named(household, w.fi.ID), http.StatusOK, nil, w.fi.ID},
		{"household, nobody named", func() *apitest.Client { return w.parent(t) }, household, logBody(household.Tracks[0].ID), http.StatusOK, nil, w.alex.ID},
		{"a shared number of one, a parent not on it names none", func() *apitest.Client { return w.parent(t) }, soleShared, logBody(soleShared.Tracks[0].ID), http.StatusOK, &w.fi.ID, w.alex.ID},
		{"a shared number of one, the person themselves", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, soleShared, logBody(soleShared.Tracks[0].ID), http.StatusOK, &w.fi.ID, w.fi.ID},
		{"a shared number of one, a kid who is not on it names none", func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, soleShared, logBody(soleShared.Tracks[0].ID), http.StatusForbidden, nil, w.wren.ID},
		{"a shared number of one, a kid names a sibling", func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, soleShared, named(soleShared, w.fi.ID), http.StatusForbidden, nil, w.wren.ID},
		{"a shared number of one, a person who is not on it", func() *apitest.Client { return w.parent(t) }, soleShared, named(soleShared, w.wren.ID), http.StatusUnprocessableEntity, nil, w.alex.ID},
		{"someone's own number, another named", func() *apitest.Client { return w.parent(t) }, own, named(own, w.wren.ID), http.StatusUnprocessableEntity, nil, w.alex.ID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := send(t, tc.client(), http.MethodPost, path(tc.goal), tc.body)
			if resp.StatusCode != tc.status {
				apitest.WantStatus(t, resp, tc.status)
				return
			}
			if tc.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.GoalEntry](t, resp).PersonID
			switch {
			case tc.credit == nil && got != nil, tc.credit != nil && (got == nil || *got != *tc.credit):
				t.Errorf("the entry is for %v, want %v", got, tc.credit)
			}
			entries, err := goals.LiveEntries(t.Context(), w.db, []int64{tc.goal.Tracks[0].ID})
			if err != nil {
				t.Fatal(err)
			}
			// Rows share a goal, so the one just taken is the newest.
			if len(entries) == 0 || entries[len(entries)-1].RecordedByID == nil || *entries[len(entries)-1].RecordedByID != tc.by {
				t.Errorf("entries = %+v, want the last recorded by %d", entries, tc.by)
			}
		})
	}
}

// TestEntryCanVoid holds canVoid on both entry lists to the void route's own
// rule: each row says whether that reader may take that entry back. A fed
// entry, which no one may void, is held in TestAFedEntryIsNotVoidedByHand.
func TestEntryCanVoid(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	kid := func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }
	other := func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }
	parent := func() *apitest.Client { return w.parent(t) }
	closed := goals.ClosedOn(march10, "reached")
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		goal   []goals.GoalOpt
		entry  []goals.EntryOpt
		want   bool
	}{
		{"a kid's own", kid, nil, nil, true},
		{"a parent on a kid's", parent, nil, nil, true},
		{"a kid on another kid's", other, nil, nil, false},
		{"a kid on a closed goal", kid, []goals.GoalOpt{closed}, nil, false},
		{"a parent on a closed goal", parent, []goals.GoalOpt{closed}, nil, true},
		{"one already voided", parent, nil, []goals.EntryOpt{goals.VoidedAt}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := goals.AHabit(t, w.db, append([]goals.GoalOpt{goals.ForEach(w.fi)}, tc.goal...)...)
			e := goals.Logged(t, w.db, g.Tracks[0], march10, *goals.Whole(1), tc.entry...)
			lists := map[string]string{
				"one goal's":   fmt.Sprintf("/api/v1/goals/%d/entries?from=2027-03-01&to=2027-03-10", g.Goal.ID),
				"every goal's": "/api/v1/goal-entries?from=2027-03-01&to=2027-03-10",
			}
			for list, path := range lists {
				got := read[wire.GoalEntryList](t, tc.client(), path).Entries
				i := slices.IndexFunc(got, func(x wire.GoalEntry) bool { return x.ID == e.ID })
				if i < 0 {
					t.Fatalf("%s list has no entry %d", list, e.ID)
				}
				if got[i].CanVoid != tc.want {
					t.Errorf("%s list: canVoid = %v, want %v", list, got[i].CanVoid, tc.want)
				}
			}
		})
	}
}
