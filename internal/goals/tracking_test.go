package goals_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// trackingBody is the whole input of a goal for named people, with the keys of
// with laid over it.
func trackingBody(title, typeKey, tracking string, owners []int64, with body) body {
	people := make([]body, 0, len(owners))
	for _, id := range owners {
		people = append(people, body{"personId": id, "role": "owner"})
	}
	g := body{
		"title": title, "typeKey": typeKey, "frame": "repeating", "period": "week", "startOn": "2027-01-04",
		"audience": "people", "tracking": tracking, "people": people, "reason": "We changed how we count it",
	}
	for k, v := range with {
		if v == nil {
			delete(g, k)
			continue
		}
		g[k] = v
	}
	return g
}

// placements reads a goal's tracks and the live entries on them.
func placements(t *testing.T, w *world, goalID int64) (entries []goals.EntryRow, tracks map[int64]goals.TrackRow) {
	t.Helper()
	all, err := goals.ListTracks(t.Context(), w.db, []int64{goalID})
	if err != nil {
		t.Fatal(err)
	}
	tracks = map[int64]goals.TrackRow{}
	ids := make([]int64, 0, len(all))
	for _, tr := range all {
		tracks[tr.ID] = tr
		ids = append(ids, tr.ID)
	}
	entries, err = goals.ListLiveEntries(t.Context(), w.db, ids)
	if err != nil {
		t.Fatal(err)
	}
	return entries, tracks
}

func personOf(tr goals.TrackRow) int64 {
	if tr.PersonID == nil {
		return 0
	}
	return *tr.PersonID
}

// countedFor is how many live entries sit on live tracks, by track person.
func countedFor(t *testing.T, w *world, goalID int64) map[int64]int {
	t.Helper()
	entries, tracks := placements(t, w, goalID)
	out := map[int64]int{}
	for _, e := range entries {
		if tr := tracks[e.TrackID]; tr.EndedOn.IsZero() {
			out[personOf(tr)]++
		}
	}
	return out
}

func TestSharedToOneEachAndBack(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 1, 20))
	alex := w.parent(t)
	count := goals.ACount(t, w.db, goals.SharedBy(w.finn, w.wren), goals.Target(quantity.Whole(12)))
	g := count.Goal.ID
	shared := count.Tracks[0]
	owners := []int64{w.finn.ID, w.wren.ID}
	each := func(with body) body {
		return trackingBody(count.Goal.Title, "count", "each", owners, lay(body{
			"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
			"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
			"targets": []body{{"personId": w.finn.ID, "targetMilli": 6000}, {"personId": w.wren.ID, "targetMilli": 6000}},
		}, with))
	}
	for i, day := range []int{4, 5, 6} {
		goals.Logged(t, w.db, shared, dates.New(2027, 1, day), quantity.Whole(int64(i+1)), goals.DoneBy(w.finn))
	}
	goals.Logged(t, w.db, shared, dates.New(2027, 1, 7), quantity.Whole(1), goals.DoneBy(w.wren))
	before, err := goals.CountEntries(t.Context(), w.db, g)
	if err != nil {
		t.Fatal(err)
	}

	// Words about unowned entries on a request that changes no tracking.
	problem(t, alex, http.MethodPut, goalPath(g), trackingBody(count.Goal.Title, "count", "shared", owners, body{
		"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
		"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
		"targets": []body{{"targetMilli": 12000}}, "unownedEntries": "leave",
	}), http.StatusUnprocessableEntity)

	// Shared to one each.
	// Saying what to do with entries that belong to nobody, when none do, changes nothing.
	got := send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), each(body{"unownedEntries": "leave"}), http.StatusOK)
	if len(got.Tracks) != 2 {
		t.Fatalf("%d tracks after the change, want one each", len(got.Tracks))
	}
	if n := countedFor(t, w, g); n[w.finn.ID] != 3 || n[w.wren.ID] != 1 || n[0] != 0 {
		t.Errorf("entries on live tracks %v, want Finn 3, Wren 1, shared 0", n)
	}
	after, _ := goals.CountEntries(t.Context(), w.db, g)
	if after != before {
		t.Errorf("%d entries after, %d before: none is deleted", after, before)
	}

	// One revision for the change, no entry edit.
	revs, _ := goals.ListRevisions(t.Context(), w.db, []int64{g})
	n := 0
	for _, r := range revs {
		if r.Field == "tracking" {
			n++
			if r.OldText != "shared" || r.NewText != "each" || r.Reason == "" {
				t.Errorf("tracking revision %+v, want shared to each with the reason", r)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d tracking revisions, want 1", n)
	}
	entries, _ := placements(t, w, g)
	for _, e := range entries {
		if edits, _ := goals.ListEntryEdits(t.Context(), w.db, e.ID); len(edits) != 0 {
			t.Errorf("entry %d has %d edit rows, want none", e.ID, len(edits))
		}
	}

	// And back: one live shared track, the shared target the sum.
	back := trackingBody(count.Goal.Title, "count", "shared", owners, body{
		"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
		"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
		"targets": []body{{}},
	})
	got = send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), back, http.StatusOK)
	if len(got.Tracks) != 1 || got.Tracks[0].PersonID != nil {
		t.Fatalf("after the way back the goal has %d tracks, want the one shared", len(got.Tracks))
	}
	if n := countedFor(t, w, g); n[0] != 4 || len(n) != 1 {
		t.Errorf("entries on live tracks %v, want all 4 on the shared one", n)
	}
	all, _ := goals.ListTracks(t.Context(), w.db, []int64{g})
	for _, tr := range all {
		if tr.PersonID == nil && (tr.ID != shared.ID || tr.TargetMilli == nil || *tr.TargetMilli != quantity.Whole(12)) {
			t.Errorf("the shared track is %d with target %v, want the reopened %d at 12", tr.ID, tr.TargetMilli, shared.ID)
		}
	}
	entries, _ = placements(t, w, g)
	for _, e := range entries {
		if e.PersonID == nil {
			t.Errorf("entry %d lost its person on the way back", e.ID)
		}
	}
}

func TestEntriesThatBelongToNobody(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 1, 20))
	alex := w.parent(t)
	count := goals.ACount(t, w.db, goals.SharedBy(w.finn, w.wren), goals.Target(quantity.Whole(12)))
	g := count.Goal.ID
	shared := count.Tracks[0]
	goals.Logged(t, w.db, shared, dates.New(2027, 1, 4), quantity.Whole(1), goals.DoneBy(w.finn))
	goals.Logged(t, w.db, shared, dates.New(2027, 1, 5), quantity.Whole(2), goals.EnteredBy(w.alex)) // nobody's
	goals.Logged(t, w.db, shared, dates.New(2027, 1, 6), quantity.Whole(3), goals.DoneBy(w.wren))

	// Wren is taken off the goal, so her entry is no current owner's.
	wrenOff := trackingBody(count.Goal.Title, "count", "shared", []int64{w.finn.ID}, body{
		"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
		"unit": body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000}, "targets": []body{{"targetMilli": 12000}},
	})
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), wrenOff, http.StatusOK)
	toEach := func(with body) body {
		return trackingBody(count.Goal.Title, "count", "each", []int64{w.finn.ID}, lay(body{
			"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
			"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
			"targets": []body{{"personId": w.finn.ID, "targetMilli": 12000}},
		}, with))
	}
	// With two entries owned by nobody the change says how many, and writes nothing.
	msg := problem(t, alex, http.MethodPut, goalPath(g), toEach(nil), http.StatusUnprocessableEntity)
	if want := "Some entries belong to nobody on this goal. Say where they go. (2)"; msg != want {
		t.Errorf("the refusal says %q, want %q", msg, want)
	}
	if n := countedFor(t, w, g); n[0] != 3 || len(n) != 1 {
		t.Errorf("after a refusal the live entries are %v, want all 3 as they were", n)
	}
	// Give needs a current owner.
	problem(t, alex, http.MethodPut, goalPath(g), toEach(body{"unownedEntries": "give"}), http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodPut, goalPath(g), toEach(body{"unownedEntries": "give", "unownedToPersonId": w.wren.ID}), http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodPut, goalPath(g), toEach(body{"unownedEntries": "leave", "unownedToPersonId": w.finn.ID}), http.StatusUnprocessableEntity)
	if n := countedFor(t, w, g); n[0] != 3 {
		t.Errorf("after refusals the live entries are %v, want all 3 still shared", n)
	}

	// Leave: they stay on the shared track, which is put away and counts for nobody.
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), toEach(body{"unownedEntries": "leave"}), http.StatusOK)
	if n := countedFor(t, w, g); n[w.finn.ID] != 1 || len(n) != 1 {
		t.Errorf("after leave the counted entries are %v, want Finn's one", n)
	}
	entries, tracks := placements(t, w, g)
	if len(entries) != 3 {
		t.Errorf("%d entries kept, want 3", len(entries))
	}
	for _, e := range entries {
		if tr := tracks[e.TrackID]; tr.PersonID == nil && !tr.EndedOn.IsZero() {
			continue
		} else if tr.PersonID != nil && *tr.PersonID != w.finn.ID {
			t.Errorf("entry %d is on a track of %d", e.ID, *tr.PersonID)
		}
	}
}

func TestGivingEntriesToSomeone(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 1, 20))
	alex := w.parent(t)
	count := goals.ACount(t, w.db, goals.SharedBy(w.finn, w.wren), goals.Target(quantity.Whole(12)))
	g := count.Goal.ID
	shared := count.Tracks[0]
	goals.Logged(t, w.db, shared, dates.New(2027, 1, 4), quantity.Whole(1), goals.DoneBy(w.finn))
	goals.Logged(t, w.db, shared, dates.New(2027, 1, 5), quantity.Whole(2), goals.EnteredBy(w.alex))
	in := trackingBody(count.Goal.Title, "count", "each", []int64{w.finn.ID, w.wren.ID}, body{
		"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
		"unit":           body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
		"targets":        []body{{"personId": w.finn.ID, "targetMilli": 6000}, {"personId": w.wren.ID, "targetMilli": 6000}},
		"unownedEntries": "give", "unownedToPersonId": w.wren.ID,
	})
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), in, http.StatusOK)
	if n := countedFor(t, w, g); n[w.finn.ID] != 1 || n[w.wren.ID] != 1 {
		t.Errorf("counted entries %v, want one each", n)
	}
	// Sent again the same words do nothing: there is no such entry left, and no change of tracking.
	problem(t, alex, http.MethodPut, goalPath(g), in, http.StatusUnprocessableEntity)
}

func TestTwoTicksOnOneDay(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 1, 20))
	alex := w.parent(t)
	habit := goals.AHabit(t, w.db, goals.SharedBy(w.finn, w.wren), goals.StartingOn(dates.New(2027, 1, 4)))
	g := habit.Goal.ID
	// Wren is looked at first as the later entry; Finn ticked first.
	finnTick := goals.Logged(t, w.db, habit.Tracks[0], dates.New(2027, 1, 5), quantity.Whole(1), goals.DoneBy(w.finn))
	goals.Logged(t, w.db, habit.Tracks[0], dates.New(2027, 1, 6), quantity.Whole(1), goals.DoneBy(w.wren))
	each := trackingBody(habit.Goal.Title, "habit", "each", []int64{w.finn.ID, w.wren.ID}, body{
		"targets": []body{{"personId": w.finn.ID, "targetMilli": 3000}, {"personId": w.wren.ID, "targetMilli": 3000}},
	})
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), each, http.StatusOK)
	// Both of them ticked the same day on their own tracks: log Wren's on the day Finn ticked.
	tracks, _ := goals.ListTracks(t.Context(), w.db, []int64{g})
	var wren goals.TrackRow
	for _, tr := range tracks {
		if tr.PersonID != nil && *tr.PersonID == w.wren.ID && tr.EndedOn.IsZero() {
			wren = tr
		}
	}
	dup := goals.Logged(t, w.db, wren, dates.New(2027, 1, 5), quantity.Whole(1))
	back := trackingBody(habit.Goal.Title, "habit", "shared", []int64{w.finn.ID, w.wren.ID}, body{"targets": []body{{"targetMilli": 3000}}})
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g), back, http.StatusOK)

	entries, trs := placements(t, w, g)
	counted := map[int64]bool{}
	for _, e := range entries {
		if trs[e.TrackID].EndedOn.IsZero() {
			counted[e.ID] = true
		}
	}
	if !counted[finnTick.ID] || counted[dup.ID] || len(counted) != 2 {
		t.Errorf("counted entries %v: want Finn's earlier tick and Wren's other day, with Wren's second tick of the 5th kept and not counted", slices.Sorted(mapsKeys(counted)))
	}
	if n, _ := goals.CountEntries(t.Context(), w.db, g); n != 3 {
		t.Errorf("%d entries after, want 3 kept", n)
	}
}

func mapsKeys(m map[int64]bool) func(func(int64) bool) {
	return func(yield func(int64) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func TestWhereTrackingCannotChange(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 1, 20))
	alex := w.parent(t)

	// A level goal is a replacement.
	m := goals.AMeasure(t, w.db, goals.SharedBy(w.finn, w.wren))
	in := trackingBody(m.Goal.Title, "measure", "each", []int64{w.finn.ID, w.wren.ID}, body{
		"frame": "by_date", "period": nil, "startOn": "2027-01-04", "dueOn": "2027-06-30", "rhythm": "month",
		"unit":    body{"kind": "mass", "label": "kg", "decimals": 0, "stepMilli": 1000},
		"targets": []body{{"personId": w.finn.ID, "startMilli": 80000, "targetMilli": 75000}, {"personId": w.wren.ID, "startMilli": 80000, "targetMilli": 75000}},
	})
	problem(t, alex, http.MethodPut, goalPath(m.Goal.ID), in, http.StatusUnprocessableEntity)

	// A household goal becomes named people first.
	h := goals.AHabit(t, w.db)
	problem(t, alex, http.MethodPut, goalPath(h.Goal.ID), habitBody(h.Goal.Title, body{
		"tracking": "each", "reason": "x", "targets": []body{{"targetMilli": 3000}},
	}), http.StatusUnprocessableEntity)

	// Words about unowned entries on a request that changes no tracking.
	problem(t, alex, http.MethodPut, goalPath(h.Goal.ID), habitBody(h.Goal.Title, body{"unownedEntries": "leave"}), http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodPut, goalPath(h.Goal.ID), habitBody(h.Goal.Title, body{"unownedToPersonId": w.finn.ID}), http.StatusUnprocessableEntity)

	// A new owner and a new tracking are two changes.
	c := goals.ACount(t, w.db, goals.SharedBy(w.finn), goals.Target(quantity.Whole(12)))
	both := trackingBody(c.Goal.Title, "count", "each", []int64{w.finn.ID, w.wren.ID}, body{
		"frame": "year", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31", "rhythm": "month",
		"unit":    body{"kind": "count", "label": "books", "decimals": 0, "stepMilli": 1000},
		"targets": []body{{"personId": w.finn.ID, "targetMilli": 6000}, {"personId": w.wren.ID, "targetMilli": 6000}},
	})
	problem(t, alex, http.MethodPut, goalPath(c.Goal.ID), both, http.StatusUnprocessableEntity)

	// A habit that counts days needs the shared target said when going back.
	d := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren), goals.StartingOn(dates.New(2027, 1, 4)))
	problem(t, alex, http.MethodPut, goalPath(d.Goal.ID), trackingBody(d.Goal.Title, "habit", "shared", []int64{w.finn.ID, w.wren.ID}, body{
		"targets": []body{{}},
	}), http.StatusUnprocessableEntity)
	if tr, _ := goals.ListTracks(t.Context(), w.db, []int64{d.Goal.ID}); len(tr) != 2 {
		t.Errorf("the refusal left %d tracks, want the 2 it had", len(tr))
	}
}

var _ = store.ErrNotFound

// lay puts the keys of with over base; a nil value takes the key out.
func lay(base, with body) body {
	for k, v := range with {
		if v == nil {
			delete(base, k)
			continue
		}
		base[k] = v
	}
	return base
}
