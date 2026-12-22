package goals_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The entry writes through the real server, as the made-up family: Alex and
// Jo, the parents, Finn and Wren, the kids. Today is Wednesday 10 March 2027.

var entriesDay = dates.New(2027, 3, 10)

// asKid is a kid signed in on a new screen.
func (w *world) asKid(t *testing.T, kid store.Person) *apitest.Client {
	t.Helper()
	return w.env.AsPerson(t, kid.ID)
}

// signedIn puts a person's session on a screen that already exists.
func (w *world) signedIn(t *testing.T, wall *apitest.Client, id int64) *apitest.Client {
	t.Helper()
	token, _, err := w.env.Auth.OpenPinSession(t.Context(), wall.DeviceID, id)
	if err != nil {
		t.Fatal(err)
	}
	c := wall.With("X-Signed-In", "yes")
	c.SetCookie(auth.PinCookieName, token)
	return c
}

func logPath(g goals.MadeGoal) string { return fmt.Sprintf("/api/v1/goals/%d/entries", g.Goal.ID) }

func entryPath(id int64) string { return fmt.Sprintf("/api/v1/goal-entries/%d", id) }

// logs posts an entry and answers the response.
func logs(t *testing.T, c *apitest.Client, g goals.MadeGoal, in wire.GoalEntryInput) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, logPath(g), in)
}

// logged posts an entry that must be accepted and answers it.
func loggedOK(t *testing.T, c *apitest.Client, g goals.MadeGoal, in wire.GoalEntryInput) wire.GoalEntry {
	t.Helper()
	resp := logs(t, c, g, in)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.GoalEntry](t, resp)
}

// refusedLog posts an entry that must be refused with the status, and
// answers the sentence.
func refusedLog(t *testing.T, c *apitest.Client, g goals.MadeGoal, in wire.GoalEntryInput, status int) string {
	t.Helper()
	return apitest.WantProblem(t, logs(t, c, g, in), status)
}

func amount(n int64) wire.GoalEntryInput { return wire.GoalEntryInput{ValueMilli: n * 1000} }

func forPerson(in wire.GoalEntryInput, p store.Person) wire.GoalEntryInput {
	in.PersonID = &p.ID
	return in
}

func onDay(in wire.GoalEntryInput, day dates.Date) wire.GoalEntryInput {
	in.On = kit.Ptr(day.String())
	return in
}

// storedEntry reads an entry's row.
func storedEntry(t *testing.T, w *world, id int64) goals.EntryRow {
	t.Helper()
	e, err := store.QueryOne(t.Context(), w.db, "read entry", func(row store.Row) (goals.EntryRow, error) {
		var e goals.EntryRow
		err := row.Scan(&e.ID, &e.PersonID, &e.RecordedByID)
		return e, err
	}, `SELECT id, person_id, recorded_by_id FROM goal_entries WHERE id = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func countOf(t *testing.T, w *world, query string, args ...any) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), w.db, "count", store.Value[int], query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func is(t *testing.T, what string, got *int64, want int64) {
	t.Helper()
	if got == nil || *got != want {
		t.Fatalf("%s: got %v, want %d", what, got, want)
	}
}

func TestWhoMayLogAGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	each := goals.ACount(t, w.db, goals.ForEach(w.finn, w.wren))
	shared := goals.ACount(t, w.db, goals.SharedBy(w.finn, w.wren))
	jos := goals.ACount(t, w.db, goals.ForEach(w.alex, w.jo))
	household := goals.ACount(t, w.db)
	finnsTrack, wrensTrack := each.Tracks[0].ID, each.Tracks[1].ID

	// Finn, here by his face, logs his own track, and nobody else's.
	finn := w.asKid(t, w.finn)
	e := loggedOK(t, finn, each, amount(1))
	is(t, "Finn's entry", e.PersonID, w.finn.ID)
	if e.TrackID != finnsTrack || !e.CanChange {
		t.Fatalf("Finn's own entry: track %d, canChange %v", e.TrackID, e.CanChange)
	}
	refusedLog(t, finn, each, forPerson(amount(1), w.wren), http.StatusForbidden)
	onWren := amount(1)
	onWren.TrackID = &wrensTrack
	refusedLog(t, finn, each, onWren, http.StatusForbidden)

	// Alex, a parent, names a kid: it is the kid's, entered by Alex.
	alex := w.parent(t)
	e = loggedOK(t, alex, each, forPerson(amount(2), w.wren))
	is(t, "for Wren", e.PersonID, w.wren.ID)
	stored := storedEntry(t, w, e.ID)
	is(t, "entered by", stored.RecordedByID, w.alex.ID)

	// A parent who names nobody on a kids' goal has no number there.
	if got := refusedLog(t, alex, each, amount(1), http.StatusUnprocessableEntity); got != "Say whose number this is." {
		t.Fatalf("a parent naming nobody: %q", got)
	}
	// Acting for a kid on a shared goal the kid owns.
	e = loggedOK(t, alex, shared, forPerson(amount(1), w.finn))
	is(t, "shared, for Finn", e.PersonID, w.finn.ID)
	// A parent who does not own the shared goal logs nothing as themselves.
	refusedLog(t, alex, shared, amount(1), http.StatusForbidden)

	// Alex names Jo on a household track, and on a track the parents share:
	// they log it themselves.
	if got := refusedLog(t, alex, household, forPerson(amount(1), w.jo), http.StatusConflict); got != "They log this one themselves." {
		t.Fatalf("household: %q", got)
	}
	sharedParents := goals.ACount(t, w.db, goals.SharedBy(w.alex, w.jo))
	if got := refusedLog(t, alex, sharedParents, forPerson(amount(1), w.jo), http.StatusConflict); got != "They log this one themselves." {
		t.Fatalf("shared by the parents: %q", got)
	}
	// Alex naming Jo on Jo's own track writes for Jo, entered by Alex; the read says so.
	e = loggedOK(t, alex, jos, forPerson(amount(1), w.jo))
	is(t, "for Jo", e.PersonID, w.jo.ID)
	is(t, "enteredById", e.EnteredByID, w.alex.ID)
	listed := read[wire.GoalEntryList](t, alex, logPath(jos)+"?from=2027-03-01&to=2027-03-31")
	if len(listed.Entries) != 1 || listed.Entries[0].EnteredByID == nil {
		t.Fatalf("the read does not say Alex entered Jo's: %+v", listed.Entries)
	}

	// The to-do list is no way round these rules: a kid ticks no one else's
	// ask, and a bare screen ticks nobody's.
	ids := goalTodoIDs(t, finn)
	if len(ids) == 0 {
		t.Fatal("Finn has no ask on his list")
	} else {
		apitest.WantStatus(t, tick(t, w.asKid(t, w.wren), ids[0], entriesDay, w.finn.ID), http.StatusForbidden)
		apitest.WantStatus(t, tick(t, w.wall(t), ids[0], entriesDay, 0), http.StatusConflict)
	}

	// A bare screen, a person who does not exist, and a proxy with no one linked.
	wall := w.wall(t)
	for _, in := range []wire.GoalEntryInput{amount(1), forPerson(amount(1), w.finn), forPerson(amount(1), w.alex)} {
		if got := refusedLog(t, wall, household, in, http.StatusConflict); got != "Tap your face first." {
			t.Fatalf("a bare screen: %q", got)
		}
	}
	ghost := amount(1)
	ghost.PersonID = kit.Ptr(int64(9999))
	if got := refusedLog(t, wall, household, ghost, http.StatusConflict); got != "Tap your face first." {
		t.Fatalf("a bare screen naming nobody real: %q", got)
	}
	if got := refusedLog(t, alex, household, ghost, http.StatusNotFound); got == "" {
		t.Fatal("a parent naming nobody real says nothing")
	}

	// A token never writes, at any scope.
	for _, scope := range []string{auth.ScopeRead, auth.ScopeWrite, auth.ScopeAdmin} {
		resp := logs(t, w.env.AsService(t, scope), household, amount(1))
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("a %s token: %d", scope, resp.StatusCode)
		}
		resp.Body.Close()
	}

	// A goal Finn may not see is not there for him.
	w.forParents(t, goals.GoalThing(each.Goal.ID))
	refusedLog(t, finn, each, amount(1), http.StatusNotFound)
	refusedLog(t, finn, goals.MadeGoal{Goal: goals.GoalRow{ID: 99999}}, amount(1), http.StatusNotFound)
}

func TestAGateStepTakesAParent(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	list := goals.AChecklist(t, w.db)
	pack, gate := list.Steps[0], list.Steps[1]
	step := func(s goals.StepRow) wire.GoalEntryInput { return wire.GoalEntryInput{StepID: &s.ID} }

	finn := w.asKid(t, w.finn)
	loggedOK(t, finn, list, step(pack))
	refusedLog(t, finn, list, step(gate), http.StatusForbidden)
	loggedOK(t, w.parent(t), list, step(gate))
	// A step that is not on this list, and a list entry with no step.
	other := goals.AChecklist(t, w.db)
	refusedLog(t, w.parent(t), list, step(other.Steps[0]), http.StatusUnprocessableEntity)
	refusedLog(t, w.parent(t), list, amount(1), http.StatusUnprocessableEntity)
	count := goals.ACount(t, w.db)
	refusedLog(t, w.parent(t), count, step(pack), http.StatusUnprocessableEntity)
}

func TestAHouseholdEntryCreditsTheHousehold(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	household := goals.ACount(t, w.db)

	byFinn := loggedOK(t, w.asKid(t, w.finn), household, amount(1))
	byAlex := loggedOK(t, w.parent(t), household, amount(1))
	for name, e := range map[string]wire.GoalEntry{"Finn's": byFinn, "Alex's": byAlex} {
		if e.PersonID != nil || e.EnteredByID != nil {
			t.Fatalf("%s entry names someone: %+v", name, e)
		}
	}
	// A parent naming a kid on a household goal still credits the household.
	byNaming := loggedOK(t, w.parent(t), household, forPerson(amount(1), w.finn))
	stored := map[int64]int64{byFinn.ID: w.finn.ID, byAlex.ID: w.alex.ID, byNaming.ID: w.alex.ID}
	for id, by := range stored {
		row := storedEntry(t, w, id)
		if row.PersonID != nil {
			t.Fatalf("entry %d is stored for person %d on a household goal", id, *row.PersonID)
		}
		is(t, "recorded by", row.RecordedByID, by)
	}
	list := read[wire.GoalEntryList](t, w.parent(t), logPath(household)+"?from=2027-03-01&to=2027-03-31")
	for _, e := range list.Entries {
		if e.PersonID != nil || e.EnteredByID != nil {
			t.Fatalf("a read names someone on a household entry: %+v", e)
		}
	}
}

func TestTheSameTickTwiceIsOneEntry(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	finn := w.asKid(t, w.finn)

	first := loggedOK(t, finn, habit, wire.GoalEntryInput{ValueMilli: 5000})
	if first.ValueMilli != 1000 {
		t.Fatalf("a tick is 1000 whatever is sent, got %d", first.ValueMilli)
	}
	second := loggedOK(t, finn, habit, wire.GoalEntryInput{})
	if second.ID != first.ID {
		t.Fatalf("the same tick twice: %d then %d", first.ID, second.ID)
	}
	if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries WHERE goal_id = $1 AND voided_at IS NULL`, habit.Goal.ID); n != 1 {
		t.Fatalf("%d live entries", n)
	}
	// Another day is another entry.
	next := loggedOK(t, finn, habit, onDay(wire.GoalEntryInput{}, entriesDay.AddDays(-1)))
	if next.ID == first.ID {
		t.Fatal("two days share an entry")
	}

	list := goals.AChecklist(t, w.db)
	step := wire.GoalEntryInput{StepID: &list.Steps[0].ID}
	one := loggedOK(t, w.parent(t), list, step)
	two := loggedOK(t, w.parent(t), list, step)
	if one.ID != two.ID {
		t.Fatalf("a step ticked twice: %d then %d", one.ID, two.ID)
	}
	if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries WHERE goal_id = $1`, list.Goal.ID); n != 1 {
		t.Fatalf("%d entries on the list", n)
	}
}

func TestAnEntryTakesWhatTheGoalShows(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	books := goals.ACount(t, w.db)
	reading := goals.AMeasure(t, w.db)
	alex := w.parent(t)

	// Whole books only: the count type shows no decimals.
	if got := refusedLog(t, alex, books, wire.GoalEntryInput{ValueMilli: 1500}, http.StatusUnprocessableEntity); got != "Use no more decimal places than this goal shows." {
		t.Fatalf("a half book: %q", got)
	}
	// A measure shows one decimal.
	loggedOK(t, alex, reading, wire.GoalEntryInput{ValueMilli: 78500})
	if got := refusedLog(t, alex, reading, wire.GoalEntryInput{ValueMilli: 78550}, http.StatusUnprocessableEntity); got != "Use no more decimal places than this goal shows." {
		t.Fatalf("a second decimal: %q", got)
	}
	if got := refusedLog(t, alex, books, onDay(amount(1), dates.New(2026, 12, 31)), http.StatusUnprocessableEntity); got != "That day is before this goal started." {
		t.Fatalf("before the start: %q", got)
	}
	if got := refusedLog(t, alex, books, onDay(amount(1), entriesDay.AddDays(1)), http.StatusUnprocessableEntity); got != "That day has not come yet." {
		t.Fatalf("tomorrow: %q", got)
	}
	loggedOK(t, alex, books, onDay(amount(1), dates.New(2027, 1, 1)))
	// A date goal has nothing to log.
	trip := goals.ACountdown(t, w.db)
	if resp := logs(t, alex, trip, amount(1)); resp.StatusCode != http.StatusUnprocessableEntity && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("an entry on a date goal: %d", resp.StatusCode)
	}
	// A closed goal is put away.
	closed := goals.ACount(t, w.db, goals.ClosedOn(dates.New(2027, 3, 1), "dropped"))
	if got := refusedLog(t, alex, closed, amount(1), http.StatusConflict); got != "This goal is put away. Bring it back to log on it." {
		t.Fatalf("a closed goal: %q", got)
	}
	// A detail that is not an object is not kept.
	bad := amount(1)
	bad.Detail = json.RawMessage(`[1]`)
	refusedLog(t, alex, books, bad, http.StatusUnprocessableEntity)
}

// The entry's person matches its track, and is NULL on a household goal
// (COL-34): the schema holds it, and the API never offers a way round it.
func TestAnEntrysPersonMatchesItsTrackThroughTheAPI(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	each := goals.ACount(t, w.db, goals.ForEach(w.finn, w.wren))
	household := goals.ACount(t, w.db)
	wrens := each.Tracks[1].ID
	alex := w.parent(t)

	// Alex names Finn but points at Wren's number: refused, nothing written.
	in := forPerson(amount(1), w.finn)
	in.TrackID = &wrens
	refusedLog(t, alex, each, in, http.StatusForbidden)
	// A track from another goal is not found.
	other := goals.ACount(t, w.db, goals.ForEach(w.finn))
	in.TrackID = &other.Tracks[0].ID
	refusedLog(t, alex, each, in, http.StatusNotFound)
	if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries`); n != 0 {
		t.Fatalf("%d entries were written by refused logs", n)
	}
	for _, e := range []wire.GoalEntry{
		loggedOK(t, alex, each, forPerson(amount(1), w.finn)),
		loggedOK(t, alex, household, forPerson(amount(1), w.finn)),
	} {
		if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries e JOIN goal_tracks t ON t.id = e.track_id
			WHERE e.id = $1 AND e.person_id IS DISTINCT FROM t.person_id AND t.person_id IS NOT NULL`, e.ID); n != 0 {
			t.Fatalf("entry %d is not its track's person's", e.ID)
		}
	}
	if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries e JOIN goals g ON g.id = e.goal_id
		WHERE g.audience = 'household' AND e.person_id IS NOT NULL`); n != 0 {
		t.Fatalf("%d household entries credit a person", n)
	}
}

func TestAnEntryIsChangedWithItsRecord(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	each := goals.ACount(t, w.db, goals.ForEach(w.finn, w.wren))
	then := time.Date(2027, 3, 17, 18, 0, 0, 0, time.UTC)
	alex, finn := w.parent(t), w.asKid(t, w.finn)

	put := func(c *apitest.Client, id int64, in wire.GoalEntryInput) *http.Response {
		t.Helper()
		return apitest.Do(t, c, http.MethodPut, entryPath(id), in)
	}
	edits := func(id int64) []wire.GoalEntryEdit {
		t.Helper()
		return read[wire.GoalEntryEditList](t, alex, entryPath(id)+"/edits").Edits
	}

	own := loggedOK(t, finn, each, amount(2))
	byAlex := loggedOK(t, alex, each, forPerson(onDay(amount(3), entriesDay.AddDays(-1)), w.finn))
	// A week on, everyone taps their face again.
	w.env.Clock.Set(then)
	alex, finn, wren := w.parent(t), w.asKid(t, w.finn), w.asKid(t, w.wren)

	// A body that changes nothing writes nothing.
	same := onDay(amount(2), entriesDay)
	apitest.WantStatus(t, put(finn, own.ID, same), http.StatusOK)
	if len(edits(own.ID)) != 0 {
		t.Fatal("a change of nothing wrote a record")
	}
	// The person it is for, whoever entered it, and a parent each change one.
	change := onDay(amount(4), entriesDay)
	change.Note = "Two more on the way home"
	resp := put(finn, own.ID, change)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalEntry](t, resp)
	if got.ValueMilli != 4000 || !got.IsEdited || got.Note != change.Note {
		t.Fatalf("the changed entry: %+v", got)
	}
	record := edits(own.ID)
	if len(record) != 1 {
		t.Fatalf("%d records", len(record))
	}
	r := record[0]
	if r.Kind != "changed" || r.OldValueMilli == nil || *r.OldValueMilli != 2000 || *r.NewValueMilli != 4000 ||
		*r.OldOn != entriesDay.String() || *r.NewOn != entriesDay.String() || *r.OldNote != "" ||
		*r.NewNote != change.Note || string(r.OldDetail) != "{}" || string(r.NewDetail) != "{}" {
		t.Fatalf("the record: %+v", r)
	}
	is(t, "changed by", r.ByID, w.finn.ID)
	if r.At != then.Format(time.RFC3339) {
		t.Fatalf("the record is dated %s", r.At)
	}
	apitest.WantStatus(t, put(finn, byAlex.ID, onDay(amount(5), entriesDay.AddDays(-1))), http.StatusOK)
	apitest.WantStatus(t, put(alex, byAlex.ID, onDay(amount(6), entriesDay.AddDays(-1))), http.StatusOK)
	if n := len(edits(byAlex.ID)); n != 2 {
		t.Fatalf("%d records after two changes", n)
	}
	// Wren is neither, so she changes nothing of Finn's.
	apitest.WantStatus(t, put(wren, own.ID, onDay(amount(9), entriesDay)), http.StatusForbidden)
	if resp := apitest.Do(t, wren, http.MethodDelete, entryPath(own.ID), nil); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("Wren removing Finn's: %d", resp.StatusCode)
	}
	// A change to detail alone is one record.
	withDetail := onDay(amount(4), entriesDay)
	withDetail.Note = change.Note
	withDetail.Detail = json.RawMessage(`{"reps": 12}`)
	apitest.WantStatus(t, put(finn, own.ID, withDetail), http.StatusOK)
	record = edits(own.ID)
	if len(record) != 2 || string(record[1].OldDetail) != "{}" || !json.Valid(record[1].NewDetail) {
		t.Fatalf("a change to detail alone: %+v", record)
	}
	// Whose it is and its step do not change.
	wrens := each.Tracks[1].ID
	moved := onDay(amount(4), entriesDay)
	moved.TrackID = &wrens
	if got := apitest.WantProblem(t, put(finn, own.ID, moved), http.StatusUnprocessableEntity); got != "Remove it and log it again." {
		t.Fatalf("changing the track: %q", got)
	}
	// The same rules of the day and the value.
	apitest.WantProblem(t, put(finn, own.ID, onDay(amount(4), entriesDay.AddDays(60))), http.StatusUnprocessableEntity)
	apitest.WantProblem(t, put(finn, own.ID, wire.GoalEntryInput{ValueMilli: 4500}), http.StatusUnprocessableEntity)
}

func TestMovingATickOntoATakenDayIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	finn := w.asKid(t, w.finn)
	a := loggedOK(t, finn, habit, onDay(wire.GoalEntryInput{}, entriesDay))
	loggedOK(t, finn, habit, onDay(wire.GoalEntryInput{}, entriesDay.AddDays(-1)))
	apitest.WantProblem(t, apitest.Do(t, finn, http.MethodPut, entryPath(a.ID), onDay(wire.GoalEntryInput{}, entriesDay.AddDays(-1))), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, finn, http.MethodPut, entryPath(a.ID), onDay(wire.GoalEntryInput{}, entriesDay.AddDays(-2))), http.StatusOK)
}

func TestRemovingAnEntryKeepsItsRow(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	each := goals.ACount(t, w.db, goals.ForEach(w.finn))
	alex, finn := w.parent(t), w.asKid(t, w.finn)
	e := loggedOK(t, finn, each, amount(3))
	apitest.WantStatus(t, apitest.Do(t, finn, http.MethodPut, entryPath(e.ID), onDay(amount(4), entriesDay)), http.StatusOK)

	before := read[wire.GoalDetail](t, alex, fmt.Sprintf("/api/v1/goals/%d", each.Goal.ID))
	del := func() *http.Response { return apitest.Do(t, finn, http.MethodDelete, entryPath(e.ID), nil) }
	apitest.WantStatus(t, del(), http.StatusNoContent)
	apitest.WantStatus(t, del(), http.StatusNoContent)

	if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries WHERE id = $1 AND voided_at IS NOT NULL`, e.ID); n != 1 {
		t.Fatal("the row did not stay, voided")
	}
	if n := countOf(t, w, `SELECT count(*)::int FROM goal_entry_edits WHERE entry_id = $1 AND action = 'remove'`, e.ID); n != 1 {
		t.Fatalf("%d removal rows", n)
	}
	after := read[wire.GoalDetail](t, alex, fmt.Sprintf("/api/v1/goals/%d", each.Goal.ID))
	if slices.Equal(before.Tracks[0].Cells, after.Tracks[0].Cells) && before.Tracks[0].Standing == after.Tracks[0].Standing {
		t.Fatal("the score did not drop")
	}
	list := read[wire.GoalEntryEditList](t, alex, entryPath(e.ID)+"/edits").Edits
	if len(list) != 2 || list[0].Kind != "changed" || list[1].Kind != "removed" || list[1].OldValueMilli != nil {
		t.Fatalf("the record: %+v", list)
	}
	apitest.WantStatus(t, apitest.Do(t, finn, http.MethodGet, entryPath(e.ID)+"/edits", nil), http.StatusForbidden)
	// A removed entry takes no change, and says so.
	apitest.WantProblem(t, apitest.Do(t, finn, http.MethodPut, entryPath(e.ID), onDay(amount(5), entriesDay)), http.StatusConflict)
}

func TestAClosedGoalsEntriesAreHeld(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	closed := goals.ACount(t, w.db, goals.ForEach(w.finn), goals.ClosedOn(dates.New(2027, 3, 1), "dropped"))
	e := goals.Logged(t, w.db, closed.Tracks[0], dates.New(2027, 2, 1), *goals.Whole(1))
	finn := w.asKid(t, w.finn)
	const putAway = "This goal is put away. Bring it back to log on it."
	if got := apitest.WantProblem(t, apitest.Do(t, finn, http.MethodPut, entryPath(e.ID), onDay(amount(2), dates.New(2027, 2, 1))), http.StatusConflict); got != putAway {
		t.Fatalf("changing on a closed goal: %q", got)
	}
	if got := apitest.WantProblem(t, apitest.Do(t, finn, http.MethodDelete, entryPath(e.ID), nil), http.StatusConflict); got != putAway {
		t.Fatalf("removing on a closed goal: %q", got)
	}
	list := read[wire.GoalEntryList](t, finn, logPath(closed)+"?from=2027-02-01&to=2027-02-01")
	if len(list.Entries) != 1 || list.Entries[0].CanChange {
		t.Fatalf("a closed goal's entry offers a change: %+v", list.Entries)
	}
}

func TestGoalEventsCarryNoValue(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	seen := goals.ACount(t, w.db)
	hidden := goals.ACount(t, w.db)
	w.forParents(t, goals.GoalThing(hidden.Goal.ID))
	alex := w.parent(t)
	events := w.env.Published(t)

	e := loggedOK(t, alex, seen, amount(7))
	if got := events(); !slices.Equal(got, []string{"goal.logged: goals,todos"}) {
		t.Fatalf("events after logging: %v", got)
	}
	loggedOK(t, alex, hidden, amount(7))
	apitest.WantStatus(t, apitest.Do(t, alex, http.MethodPut, entryPath(e.ID), onDay(amount(8), entriesDay)), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, alex, http.MethodDelete, entryPath(e.ID), nil), http.StatusNoContent)
	if got := events(); len(got) != 3 {
		t.Fatalf("events after a log, a change and a removal: %v", got)
	}
	refusedLog(t, alex, seen, onDay(amount(7), entriesDay.AddDays(5)), http.StatusUnprocessableEntity)
	if got := events(); len(got) != 0 {
		t.Fatalf("a refused log told the house: %v", got)
	}
}

func TestKidLockClosesEntries(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	household := goals.ACount(t, w.db)
	wall := w.wall(t)
	alex := w.signedIn(t, wall, w.alex.ID)
	apitest.WantStatus(t, apitest.Do(t, alex, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)

	finn := w.signedIn(t, wall, w.finn.ID)
	if resp := logs(t, finn, household, amount(1)); resp.StatusCode != http.StatusLocked {
		t.Fatalf("a kid on a locked screen: %d", resp.StatusCode)
	}
	// A parent's goes through, signed in again on the same screen.
	apitest.WantStatus(t, logs(t, w.signedIn(t, wall, w.alex.ID), household, amount(1)), http.StatusOK)
}

// atOnce posts the same entry from two screens together and answers both.
func atOnce(t *testing.T, c *apitest.Client, g goals.MadeGoal, in wire.GoalEntryInput) [2]wire.GoalEntry {
	t.Helper()
	var out [2]wire.GoalEntry
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			resp := logs(t, c, g, in)
			apitest.WantStatus(t, resp, http.StatusOK)
			out[i] = apitest.Decode[wire.GoalEntry](t, resp)
		}()
	}
	close(start)
	wg.Wait()
	return out
}

func TestTwoTapsAtOnceAreOneEntry(t *testing.T) {
	t.Parallel()
	w := newWorld(t, entriesDay)
	finn := w.asKid(t, w.finn)
	habit := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	list := goals.AChecklist(t, w.db)
	for name, c := range map[string]struct {
		g  goals.MadeGoal
		in wire.GoalEntryInput
		by *apitest.Client
	}{
		"a daily tick": {habit, wire.GoalEntryInput{}, finn},
		"a step":       {list, wire.GoalEntryInput{StepID: &list.Steps[0].ID}, w.parent(t)},
	} {
		got := atOnce(t, c.by, c.g, c.in)
		if got[0].ID != got[1].ID {
			t.Fatalf("%s: two entries, %d and %d", name, got[0].ID, got[1].ID)
		}
		if n := countOf(t, w, `SELECT count(*)::int FROM goal_entries WHERE goal_id = $1 AND voided_at IS NULL`, c.g.Goal.ID); n != 1 {
			t.Fatalf("%s: %d live entries", name, n)
		}
	}
}
