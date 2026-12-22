package goals

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func wantNotFound(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, store.ErrNotFound) {
		t.Errorf("%s: %v, want store.ErrNotFound", what, err)
	}
}

// TestTheChangeTablesReadBackWhatWasWritten is each query on goal_revisions,
// goal_skips and goal_entry_edits, written and read back.
func TestTheChangeTablesReadBackWhatWasWritten(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	count := aCount(t, db, forEach(fam.finn, fam.wren))
	other := aMeasure(t, db, forEach(fam.alex), startsAt(quantity.Whole(90)))

	// Revisions: a number, a weekday mask going to "any day", an end date going away, a move.
	track := count.Tracks[0].ID
	revs := []revisionRow{
		{
			GoalID: count.Goal.ID, TrackID: &track, Field: "target_milli", OldMilli: whole(12), NewMilli: whole(15),
			EffectiveOn: dates.New(2027, 6, 1), Reason: "Aim higher", ChangedByID: &fam.alex.ID,
		},
		{GoalID: count.Goal.ID, Field: "weekdays", OldMask: 5, EffectiveOn: dates.New(2027, 3, 1), Reason: "Any day now"},
		{GoalID: count.Goal.ID, Field: "due_on", OldDate: dates.New(2027, 12, 31), EffectiveOn: dates.New(2027, 3, 1), Reason: "No end"},
		{GoalID: count.Goal.ID, Field: "period", NewText: "week", EffectiveOn: dates.New(2027, 3, 1), Reason: "Weekly"},
		{
			GoalID: count.Goal.ID, Field: "container_id", OldContainerID: &count.Goal.ContainerID,
			NewContainerID: &other.Goal.ContainerID, EffectiveOn: dates.New(2027, 4, 1), Reason: "Moved",
		},
		{GoalID: other.Goal.ID, Field: "is_catch_up", OldText: "off", NewText: "on", EffectiveOn: dates.New(2027, 2, 1), Reason: "Catch up"},
	}
	for i, r := range revs {
		made, err := createRevision(ctx, db, r, at)
		if err != nil {
			t.Fatalf("revision %d: %v", i, err)
		}
		r.ID, r.CreatedAt = made.ID, made.CreatedAt
		if !reflectEqualRevision(made, r) {
			t.Errorf("revision %d reads back as %+v, wrote %+v", i, made, r)
		}
		revs[i] = made
	}
	got, err := listRevisions(ctx, db, []int64{count.Goal.ID, other.Goal.ID})
	if err != nil {
		t.Fatal(err)
	}
	// By goal, then the day they take effect, then the order they were written.
	order := []int64{revs[1].ID, revs[2].ID, revs[3].ID, revs[4].ID, revs[0].ID, revs[5].ID}
	ids := make([]int64, 0, len(got))
	for _, r := range got {
		ids = append(ids, r.ID)
	}
	if !slices.Equal(ids, order) {
		t.Errorf("revisions come goal by goal in the order they take effect: %v, want %v", ids, order)
	}
	if none, err := listRevisions(ctx, db, nil); err != nil || len(none) != 0 {
		t.Errorf("no goals, no revisions: %v, %v", none, err)
	}

	// Skips, pauses and time away share a table and are read apart.
	week := func(goal int64, person *int64) skipRow {
		return skipRow{GoalID: &goal, PersonID: person, FromOn: fixtureDay, ToOn: fixtureDay.AddDays(6), Reason: "Camp", CreatedByID: &fam.jo.ID}
	}
	skip, err := createSkip(ctx, db, week(count.Goal.ID, &fam.finn.ID), at)
	if err != nil || skip.Kind != "skip" || *skip.PersonID != fam.finn.ID || skip.Reason != "Camp" || *skip.CreatedByID != fam.jo.ID {
		t.Fatalf("a skip: %+v, %v", skip, err)
	}
	everyone, err := createSkip(ctx, db, week(count.Goal.ID, nil), at)
	if err != nil || everyone.PersonID != nil {
		t.Fatalf("a skip for everyone on the goal: %+v, %v", everyone, err)
	}
	pause := week(other.Goal.ID, nil)
	pause.Kind, pause.CreatedByID = "paused", nil
	paused, err := createSkip(ctx, db, pause, at)
	if err != nil || paused.Kind != "paused" {
		t.Fatalf("a pause: %+v, %v", paused, err)
	}
	away, err := createAway(ctx, db, skipRow{
		PersonID: &fam.wren.ID, FromOn: fixtureDay.AddDays(7), ToOn: fixtureDay.AddDays(13),
		GoalID: &count.Goal.ID, Kind: "skip", CreatedByID: &fam.alex.ID,
	}, at)
	if err != nil || away.Kind != "away" || away.GoalID != nil || *away.PersonID != fam.wren.ID {
		t.Fatalf("time away is for no goal, whatever it was handed: %+v, %v", away, err)
	}
	household, err := createAway(ctx, db, skipRow{FromOn: fixtureDay.AddDays(20), ToOn: fixtureDay.AddDays(22)}, at)
	if err != nil || household.PersonID != nil {
		t.Fatalf("time away for the household: %+v, %v", household, err)
	}

	skips, err := listSkips(ctx, db, []int64{count.Goal.ID, other.Goal.ID})
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{skip.ID, everyone.ID, paused.ID}; !slices.Equal(skipIDs(skips), want) {
		t.Errorf("skips, goal by goal and without time away: %v, want %v", skipIDs(skips), want)
	}
	aways, err := listAway(ctx, db)
	if err != nil || !slices.Equal(skipIDs(aways), []int64{away.ID, household.ID}) {
		t.Errorf("time away, oldest first and without skips: %v, %v", skipIDs(aways), err)
	}
	if s, err := getSkip(ctx, db, skip.ID); err != nil || s.ID != skip.ID {
		t.Errorf("get skip: %+v, %v", s, err)
	}
	_, err = getSkip(ctx, db, away.ID)
	wantNotFound(t, "a skip read as time away", err)
	if a, err := getAway(ctx, db, away.ID); err != nil || a.ID != away.ID {
		t.Errorf("get away: %+v, %v", a, err)
	}
	_, err = getAway(ctx, db, skip.ID)
	wantNotFound(t, "time away read as a skip", err)

	if same, err := findSameSkip(ctx, db, count.Goal.ID, &fam.finn.ID, fixtureDay, fixtureDay.AddDays(6)); err != nil || same.ID != skip.ID {
		t.Errorf("the same skip for the same person: %+v, %v", same, err)
	}
	if same, err := findSameSkip(ctx, db, count.Goal.ID, nil, fixtureDay, fixtureDay.AddDays(6)); err != nil || same.ID != everyone.ID {
		t.Errorf("a nil person is the skip for everyone, not for anyone: %+v, %v", same, err)
	}
	_, err = findSameSkip(ctx, db, count.Goal.ID, &fam.wren.ID, fixtureDay, fixtureDay.AddDays(6))
	wantNotFound(t, "another person's skip", err)
	_, err = findSameSkip(ctx, db, count.Goal.ID, &fam.finn.ID, fixtureDay, fixtureDay.AddDays(5))
	wantNotFound(t, "another window", err)

	if o, err := findOverlappingAway(ctx, db, &fam.wren.ID, fixtureDay.AddDays(13), fixtureDay.AddDays(20)); err != nil || o.ID != away.ID {
		t.Errorf("time away that shares its last day: %+v, %v", o, err)
	}
	if o, err := findOverlappingAway(ctx, db, nil, fixtureDay.AddDays(22), fixtureDay.AddDays(30)); err != nil || o.ID != household.ID {
		t.Errorf("household time away that shares its last day: %+v, %v", o, err)
	}
	_, err = findOverlappingAway(ctx, db, &fam.wren.ID, fixtureDay.AddDays(14), fixtureDay.AddDays(20))
	wantNotFound(t, "time away that has ended", err)
	_, err = findOverlappingAway(ctx, db, &fam.finn.ID, fixtureDay.AddDays(7), fixtureDay.AddDays(13))
	wantNotFound(t, "another person's time away", err)
	_, err = findOverlappingAway(ctx, db, nil, fixtureDay.AddDays(7), fixtureDay.AddDays(13))
	wantNotFound(t, "the household's, which is not Wren's", err)

	wantNotFound(t, "delete a skip as time away", deleteAway(ctx, db, skip.ID))
	wantNotFound(t, "delete time away as a skip", deleteSkip(ctx, db, away.ID))
	for _, err := range []error{deleteSkip(ctx, db, skip.ID), deleteAway(ctx, db, away.ID)} {
		if err != nil {
			t.Error(err)
		}
	}
	_, err = getSkip(ctx, db, skip.ID)
	wantNotFound(t, "a deleted skip", err)

	// The record of an entry: an edit holds all eight, the others who and when.
	entry := logged(t, db, count.Tracks[0], fixtureDay, quantity.Whole(1))
	logged(t, db, count.Tracks[1], fixtureDay, quantity.Whole(1))
	untouched := logged(t, db, count.Tracks[1], fixtureDay.AddDays(1), quantity.Whole(1))
	old, now := "", "two chapters"
	edit, err := createEntryEdit(ctx, db, entryEditRow{
		EntryID: entry.ID, Action: "edit", OldOnDate: fixtureDay, NewOnDate: fixtureDay.AddDays(1),
		OldValueMilli: whole(1), NewValueMilli: whole(2), OldNote: &old, NewNote: &now,
		OldDetail: json.RawMessage(`{}`), NewDetail: json.RawMessage(`{"pages": 40}`), ChangedByID: &fam.finn.ID,
	}, at)
	if err != nil || edit.Action != "edit" || *edit.NewNote != now || string(edit.NewDetail) != `{"pages": 40}` ||
		edit.NewOnDate != fixtureDay.AddDays(1) || *edit.NewValueMilli != quantity.Whole(2) || *edit.ChangedByID != fam.finn.ID {
		t.Fatalf("an edit: %+v, %v", edit, err)
	}
	removal, err := createEntryEdit(ctx, db, entryEditRow{EntryID: entry.ID, Action: "remove", ChangedByID: &fam.jo.ID}, at)
	if err != nil || removal.OldNote != nil || removal.NewDetail != nil || !removal.OldOnDate.IsZero() || removal.OldValueMilli != nil {
		t.Fatalf("a removal holds who and when only: %+v, %v", removal, err)
	}
	record, err := listEntryEdits(ctx, db, entry.ID)
	if err != nil || len(record) != 2 || record[0].ID != edit.ID || record[1].ID != removal.ID {
		t.Errorf("an entry's record, oldest first: %+v, %v", record, err)
	}
	edited, err := listEditedEntryIDs(ctx, db, []int64{entry.ID, untouched.ID})
	if err != nil || !slices.Equal(edited, []int64{entry.ID}) {
		t.Errorf("only the entry with a record is edited: %v, %v", edited, err)
	}
	if edited, err := listEditedEntryIDs(ctx, db, nil); err != nil || len(edited) != 0 {
		t.Errorf("no entries, none edited: %v, %v", edited, err)
	}
}

func skipIDs(rows []skipRow) []int64 {
	ids := make([]int64, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	return ids
}

// reflectEqualRevision compares two revisions by value, pointers followed.
func reflectEqualRevision(a, b revisionRow) bool {
	ptr := func(x, y *int64) bool { return (x == nil && y == nil) || (x != nil && y != nil && *x == *y) }
	amount := func(x, y *quantity.Quantity) bool {
		return (x == nil && y == nil) || (x != nil && y != nil && *x == *y)
	}
	return a.ID == b.ID && a.GoalID == b.GoalID && ptr(a.TrackID, b.TrackID) && a.Field == b.Field &&
		amount(a.OldMilli, b.OldMilli) && amount(a.NewMilli, b.NewMilli) && a.OldMask == b.OldMask &&
		a.NewMask == b.NewMask && a.OldDate == b.OldDate && a.NewDate == b.NewDate && a.OldText == b.OldText &&
		a.NewText == b.NewText && ptr(a.OldContainerID, b.OldContainerID) && ptr(a.NewContainerID, b.NewContainerID) &&
		a.EffectiveOn == b.EffectiveOn && a.Reason == b.Reason && ptr(a.ChangedByID, b.ChangedByID) &&
		a.CreatedAt.Equal(b.CreatedAt)
}

// TestTheWriteQueriesReadBackWhatWasWritten is each update, set and count
// phase 5's writes call on the tables phase 3 made.
func TestTheWriteQueriesReadBackWhatWasWritten(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now().Truncate(time.Microsecond)
	later := at.Add(time.Hour)
	fam := aFamily(t, db)

	// Entries.
	list := aChecklist(t, db, forEach(fam.finn))
	habit := aHabit(t, db)
	tick := logged(t, db, list.Tracks[0], fixtureDay, quantity.Scale, ticking(list.Steps[0]))
	if e, err := getEntry(ctx, db, tick.ID); err != nil || e.ID != tick.ID {
		t.Errorf("get entry: %+v, %v", e, err)
	}
	_, err := getEntry(ctx, db, 999999)
	wantNotFound(t, "an entry that does not exist", err)
	if e, err := findLiveStepTick(ctx, db, list.Tracks[0].ID, list.Steps[0].ID); err != nil || e.ID != tick.ID {
		t.Errorf("the live step tick: %+v, %v", e, err)
	}
	_, err = findLiveStepTick(ctx, db, list.Tracks[0].ID, list.Steps[1].ID)
	wantNotFound(t, "a step nobody ticked", err)
	day := logged(t, db, habit.Tracks[0], fixtureDay, quantity.Scale)
	if e, err := findLiveTick(ctx, db, habit.Tracks[0].ID, fixtureDay); err != nil || e.ID != day.ID {
		t.Errorf("the live tick: %+v, %v", e, err)
	}
	_, err = findLiveTick(ctx, db, habit.Tracks[0].ID, fixtureDay.AddDays(1))
	wantNotFound(t, "a day nobody ticked", err)

	day.OnDate, day.ValueMilli, day.Note, day.Detail = fixtureDay.AddDays(1), quantity.Whole(2), "edited", json.RawMessage(`{"min": 20}`)
	day.PersonID = &fam.alex.ID // not written: whose an entry is does not change
	updated, err := updateEntry(ctx, db, day, later)
	if err != nil || updated.OnDate != fixtureDay.AddDays(1) || updated.ValueMilli != quantity.Whole(2) || updated.Note != "edited" ||
		string(updated.Detail) != `{"min": 20}` || updated.PersonID != nil || !updated.UpdatedAt.Equal(later) {
		t.Errorf("an update changes day, value, note and detail only: %+v, %v", updated, err)
	}
	if cleared, err := updateEntry(ctx, db, entryRow{ID: day.ID, OnDate: fixtureDay, ValueMilli: quantity.Scale}, later); err != nil || string(cleared.Detail) != "{}" {
		t.Errorf("an empty detail is {}: %+v, %v", cleared, err)
	}
	_, err = updateEntry(ctx, db, entryRow{ID: 999999}, later)
	wantNotFound(t, "update an entry that does not exist", err)
	voided, err := voidEntry(ctx, db, day.ID, later)
	if err != nil || voided.VoidedAt == nil || !voided.VoidedAt.Equal(later) {
		t.Errorf("void: %+v, %v", voided, err)
	}
	_, err = voidEntry(ctx, db, day.ID, later.Add(time.Hour))
	wantNotFound(t, "void an entry twice", err)
	_, err = findLiveTick(ctx, db, habit.Tracks[0].ID, fixtureDay)
	wantNotFound(t, "a voided tick", err)
	if n, err := countEntries(ctx, db, habit.Goal.ID); err != nil || n != 1 {
		t.Errorf("a voided entry still counts as used: %d, %v", n, err)
	}
	if n, err := countEntries(ctx, db, aHabit(t, db).Goal.ID); err != nil || n != 0 {
		t.Errorf("an unused goal has no entries: %d, %v", n, err)
	}

	// Moving entries between tracks of one goal, and who is left without an owner.
	shared := aCount(t, db, sharedBy(fam.finn, fam.wren))
	logged(t, db, shared.Tracks[0], fixtureDay, quantity.Scale, doneBy(fam.finn))
	logged(t, db, shared.Tracks[0], fixtureDay.AddDays(1), quantity.Scale, doneBy(fam.wren))
	logged(t, db, shared.Tracks[0], fixtureDay.AddDays(2), quantity.Scale, voidedAt, doneBy(fam.wren))
	logged(t, db, shared.Tracks[0], fixtureDay.AddDays(3), quantity.Scale)
	if n, err := countUnownedEntries(ctx, db, shared.Tracks[0].ID, []int64{fam.finn.ID, fam.wren.ID}); err != nil || n != 1 {
		t.Errorf("one live entry is nobody's: %d, %v", n, err)
	}
	if n, err := countUnownedEntries(ctx, db, shared.Tracks[0].ID, []int64{fam.finn.ID}); err != nil || n != 2 {
		t.Errorf("with Wren gone from the owners, two are: %d, %v", n, err)
	}
	if n, err := countUnownedEntries(ctx, db, shared.Tracks[0].ID, nil); err != nil || n != 3 {
		t.Errorf("with no owner, every live entry: %d, %v", n, err)
	}
	for _, p := range []store.Person{fam.finn, fam.wren} {
		if _, err := insertGoalPerson(ctx, db, goalPersonRow{GoalID: shared.Goal.ID, PersonID: p.ID, Role: "owner"}, at); err != nil && !errors.Is(err, store.ErrConflict) {
			t.Fatal(err)
		}
	}

	// Goals, their people, tracks and steps.
	goal := aCount(t, db, forEach(fam.finn, fam.wren), supportedBy(fam.jo))
	g := goal.Goal
	g.Title, g.ShortTitle, g.Why, g.TypeKey, g.UnitLabel, g.Decimals = "Read more", "Read", "Because", "count", "volumes", 1
	g.Rhythm, g.Weekdays, g.IsCatchUp, g.StartOn, g.DueOn = "week", 5, false, dates.New(2027, 1, 2), dates.New(2027, 6, 30)
	g.Frame, g.Period = "repeating", "week"
	g.ClosedOn, g.Outcome = dates.New(2027, 5, 1), "reached" // not written by updateGoal
	moved, err := updateGoal(ctx, db, g, later)
	if err != nil || moved.Title != "Read more" || moved.Weekdays != 5 || moved.DueOn != dates.New(2027, 6, 30) ||
		moved.Decimals != 1 || !moved.ClosedOn.IsZero() || moved.Outcome != "" || !moved.UpdatedAt.Equal(later) {
		t.Errorf("update goal: %+v, %v", moved, err)
	}
	closed, err := setGoalOutcome(ctx, db, g.ID, dates.New(2027, 5, 1), "dropped", later)
	if err != nil || closed.ClosedOn != dates.New(2027, 5, 1) || closed.Outcome != "dropped" {
		t.Errorf("close: %+v, %v", closed, err)
	}
	reopened, err := clearGoalOutcome(ctx, db, g.ID, later)
	if err != nil || !reopened.ClosedOn.IsZero() || reopened.Outcome != "" {
		t.Errorf("reopen: %+v, %v", reopened, err)
	}
	archived, err := setGoalArchived(ctx, db, g.ID, &later, later)
	if err != nil || archived.ArchivedAt == nil || !archived.ArchivedAt.Equal(later) {
		t.Errorf("archive: %+v, %v", archived, err)
	}
	if back, err := setGoalArchived(ctx, db, g.ID, nil, later); err != nil || back.ArchivedAt != nil {
		t.Errorf("unarchive: %+v, %v", back, err)
	}
	if s, err := setGoalStreakFrom(ctx, db, g.ID, fixtureDay, later); err != nil || s.StreakFromOn != fixtureDay {
		t.Errorf("streak from: %+v, %v", s, err)
	}
	_, err = updateGoal(ctx, db, goalRow{ID: 999999}, later)
	wantNotFound(t, "update a goal that does not exist", err)

	left, err := setGoalPersonLeft(ctx, db, g.ID, fam.jo.ID, dates.New(2027, 2, 1), later)
	if err != nil || left.LeftOn != dates.New(2027, 2, 1) || !left.UpdatedAt.Equal(later) {
		t.Errorf("a supporter leaves: %+v, %v", left, err)
	}
	if back, err := setGoalPersonLeft(ctx, db, g.ID, fam.jo.ID, dates.Date{}, later); err != nil || !back.LeftOn.IsZero() {
		t.Errorf("and comes back: %+v, %v", back, err)
	}
	_, err = setGoalPersonLeft(ctx, db, g.ID, fam.alex.ID, dates.New(2027, 2, 1), later)
	wantNotFound(t, "a person who was never on the goal", err)

	tr := goal.Tracks[0]
	tr.StartMilli, tr.TargetMilli, tr.FloorMilli, tr.SortOrder = whole(1), whole(20), whole(5), 9
	tr.PersonID = &fam.wren.ID // not written
	changed, err := updateTrack(ctx, db, tr, later)
	if err != nil || *changed.TargetMilli != quantity.Whole(20) || *changed.FloorMilli != quantity.Whole(5) || changed.SortOrder != 9 ||
		*changed.PersonID != fam.finn.ID {
		t.Errorf("update track: %+v, %v", changed, err)
	}
	ended, err := endTrack(ctx, db, tr.ID, dates.New(2027, 3, 1), later)
	if err != nil || ended.EndedOn != dates.New(2027, 3, 1) {
		t.Errorf("end track: %+v, %v", ended, err)
	}
	if again, err := reopenTrack(ctx, db, tr.ID, later); err != nil || !again.EndedOn.IsZero() {
		t.Errorf("reopen track: %+v, %v", again, err)
	}

	step := list.Steps[1]
	step.Title, step.SortOrder, step.IsGate, step.WeekOf, step.DueOn = "Check the roof box", 7, false, dates.New(2027, 1, 4), dates.New(2027, 1, 8)
	step.GoalID = 999999 // not written
	renamed, err := updateStep(ctx, db, step, later)
	if err != nil || renamed.Title != "Check the roof box" || renamed.SortOrder != 7 || renamed.IsGate || renamed.GoalID != list.Goal.ID ||
		renamed.WeekOf != dates.New(2027, 1, 4) || renamed.DueOn != dates.New(2027, 1, 8) {
		t.Errorf("update step: %+v, %v", renamed, err)
	}
	gone, err := removeStep(ctx, db, step.ID, later)
	if err != nil || gone.RemovedAt == nil || !gone.RemovedAt.Equal(later) {
		t.Errorf("remove step: %+v, %v", gone, err)
	}
	_, err = removeStep(ctx, db, step.ID, later.Add(time.Hour))
	wantNotFound(t, "remove a step twice", err)

	// Moving entries: the shared track's entries to Finn's own track.
	each := aCount(t, db, forEach(fam.finn))
	move := logged(t, db, each.Tracks[0], fixtureDay, quantity.Scale)
	other := aCount(t, db, forEach(fam.finn, fam.wren))
	e1 := logged(t, db, other.Tracks[0], fixtureDay, quantity.Scale)
	moved1, err := moveEntriesToTrack(ctx, db, other.Tracks[0].ID, other.Tracks[1], later)
	if err != nil || moved1 != 1 {
		t.Fatalf("move entries: %d, %v", moved1, err)
	}
	if e, err := getEntry(ctx, db, e1.ID); err != nil || e.TrackID != other.Tracks[1].ID || *e.PersonID != fam.wren.ID || !e.UpdatedAt.Equal(later) {
		t.Errorf("an entry moved to a person's track is theirs: %+v, %v", e, err)
	}
	if n, err := moveEntriesToTrack(ctx, db, each.Tracks[0].ID, other.Tracks[0], later); err != nil || n != 0 {
		t.Errorf("only entries of the same goal move: %d, %v", n, err)
	}
	if e, err := getEntry(ctx, db, move.ID); err != nil || e.TrackID != each.Tracks[0].ID {
		t.Errorf("an entry of another goal stayed: %+v, %v", e, err)
	}

	// Deleting a goal takes what hangs from it; a goal another continues stays.
	tracked := aCount(t, db, forEach(fam.finn))
	again := aCount(t, db, forEach(fam.finn), with(func(g *goalRow) { g.ContinuesGoalID, g.ContinuesKind = &tracked.Goal.ID, "repeat" }))
	if err := deleteGoal(ctx, db, tracked.Goal.ID); !errors.Is(err, store.ErrReferenced) {
		t.Errorf("a goal another continues cannot be deleted: %v", err)
	}
	if err := deleteGoal(ctx, db, again.Goal.ID); err != nil {
		t.Errorf("delete goal: %v", err)
	}
	wantNotFound(t, "delete a goal twice", deleteGoal(ctx, db, again.Goal.ID))
	if err := deleteGoal(ctx, db, tracked.Goal.ID); err != nil {
		t.Errorf("a goal nothing continues is deleted: %v", err)
	}
}

// TestTheContainerWritesKeepTheTreeWhole is updateContainer, the order, the
// put-away stamp, the open-goal count and the move that renumbers a branch.
func TestTheContainerWritesKeepTheTreeWhole(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	later := db.Now().Add(time.Hour).Truncate(time.Microsecond)
	fam := aFamily(t, db)

	top := aContainer(t, db, named("Top"))
	side := aContainer(t, db, named("Side"), sortedAt(5))
	mid := aContainer(t, db, named("Mid"), inside(top))
	low := aContainer(t, db, named("Low"), inside(mid))
	other := aContainer(t, db, named("Other"), inside(side))
	aCount(t, db, placedIn(low), forEach(fam.finn))
	aCount(t, db, placedIn(mid), forEach(fam.finn), closedOn(dates.New(2027, 2, 1), "reached"))
	aCount(t, db, placedIn(top), forEach(fam.finn))

	if n, err := nextContainerSortOrder(ctx, db, nil); err != nil || n != 6 {
		t.Errorf("the next place among the top containers: %d, %v", n, err)
	}
	if n, err := nextContainerSortOrder(ctx, db, &top.ID); err != nil || n != 1 {
		t.Errorf("the first place under a container whose child has the default order: %d, %v", n, err)
	}
	if n, err := nextContainerSortOrder(ctx, db, &low.ID); err != nil || n != 1 {
		t.Errorf("the first place in an empty container: %d, %v", n, err)
	}
	under, err := listContainersUnder(ctx, db, top.ID)
	if err != nil || len(under) != 2 || under[0].ID != mid.ID || under[1].ID != low.ID {
		t.Errorf("everything below a container, a level at a time: %+v, %v", under, err)
	}
	if none, err := listContainersUnder(ctx, db, low.ID); err != nil || len(none) != 0 {
		t.Errorf("nothing below a leaf: %v, %v", none, err)
	}
	if n, err := countOpenGoalsUnder(ctx, db, top.ID); err != nil || n != 2 {
		t.Errorf("open goals in a container and below, closed ones left out: %d, %v", n, err)
	}
	if n, err := countOpenGoalsUnder(ctx, db, mid.ID); err != nil || n != 1 {
		t.Errorf("open goals below a container: %d, %v", n, err)
	}
	if n, err := countOpenGoalsUnder(ctx, db, side.ID); err != nil || n != 0 {
		t.Errorf("no goals: %d, %v", n, err)
	}

	low.Name, low.Note, low.StartOn, low.EndOn, low.SortOrder = "Lower", "a note", dates.New(2027, 1, 1), dates.New(2027, 6, 1), 3
	low.Depth = 1 // not written
	renamed, err := updateContainer(ctx, db, low, later)
	if err != nil || renamed.Name != "Lower" || renamed.Note != "a note" || renamed.EndOn != dates.New(2027, 6, 1) ||
		renamed.SortOrder != 3 || renamed.Depth != 3 || !renamed.UpdatedAt.Equal(later) {
		t.Errorf("update container: %+v, %v", renamed, err)
	}
	_, err = updateContainer(ctx, db, containerRow{ID: 999999, Name: "None"}, later)
	wantNotFound(t, "update a container that does not exist", err)

	away, err := setContainerPutAway(ctx, db, mid.ID, dates.New(2027, 3, 1), later)
	if err != nil || away.PutAwayOn != dates.New(2027, 3, 1) {
		t.Errorf("put away: %+v, %v", away, err)
	}
	if back, err := clearContainerPutAway(ctx, db, mid.ID, later); err != nil || !back.PutAwayOn.IsZero() {
		t.Errorf("bring back: %+v, %v", back, err)
	}

	// Mid and Low move under Other (depth 2): one level deeper each.
	n, err := setContainerDepths(ctx, db, mid.ID, &other.ID, 1, later)
	if err != nil || n != 2 {
		t.Fatalf("a move renumbers the container and what is under it: %d, %v", n, err)
	}
	for id, depth := range map[int64]int{mid.ID: 3, low.ID: 4} {
		if c, err := getContainer(ctx, db, id); err != nil || c.Depth != depth || !c.UpdatedAt.Equal(later) {
			t.Errorf("container %d after the move: %+v, %v", id, c, err)
		}
	}
	if c, _ := getContainer(ctx, db, mid.ID); c.ParentContainerID == nil || *c.ParentContainerID != other.ID {
		t.Errorf("the moved container's parent: %+v", c)
	}
	if c, _ := getContainer(ctx, db, low.ID); *c.ParentContainerID != mid.ID {
		t.Errorf("what is under it keeps its parent: %+v", c)
	}
	// One more level is past four, and the schema says so.
	if _, err := setContainerDepths(ctx, db, mid.ID, &low.ID, 1, later); err == nil {
		t.Error("a move past four levels was taken")
	}
	// A move to the top.
	if n, err := setContainerDepths(ctx, db, mid.ID, nil, -2, later); err != nil || n != 2 {
		t.Errorf("to the top: %d, %v", n, err)
	}
	if c, _ := getContainer(ctx, db, low.ID); c.Depth != 2 {
		t.Errorf("what is under it comes up with it: %+v", c)
	}
}
