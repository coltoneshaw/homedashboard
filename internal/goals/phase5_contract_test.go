package goals_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The contract step of phase 5 (P5.1): the three tables it adds, read back
// through the server.

// marksOf is the outcomes of a track's record, oldest first.
func marksOf(g wire.GoalDetail) []string {
	var out []string
	if len(g.Tracks) == 0 || g.Tracks[0].Record == nil {
		return out
	}
	for _, m := range g.Tracks[0].Record.Marks {
		out = append(out, m.Outcome)
	}
	return out
}

func TestARevisionIsReadBackInForce(t *testing.T) {
	t.Parallel()
	// Finn reads three books by 15 February, a Monday seven weeks into the
	// year. The goal asks for 6, and from 1 March for 12.
	w := newWorld(t, dates.New(2027, 3, 10))
	count := goals.ACount(t, w.db, goals.ForEach(w.finn), goals.With(func(g *goals.GoalRow) { g.Rhythm = "whole" }))
	for _, d := range []dates.Date{dates.New(2027, 1, 20), dates.New(2027, 2, 2), dates.New(2027, 2, 14)} {
		goals.Logged(t, w.db, count.Tracks[0], d, quantity.Scale)
	}
	track := count.Tracks[0].ID
	_, err := goals.CreateRevision(t.Context(), w.db, goals.RevisionRow{
		GoalID: count.Goal.ID, TrackID: &track, Field: "target_milli", OldMilli: goals.Whole(6), NewMilli: goals.Whole(12),
		EffectiveOn: dates.New(2027, 3, 1), Reason: "Aim higher", ChangedByID: &w.alex.ID,
	}, w.db.Now())
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/api/v1/goals/%d", count.Goal.ID)
	detail := read[wire.GoalDetail](t, w.parent(t), path)
	if len(detail.Revisions) != 1 {
		t.Fatalf("revisions: %+v", detail.Revisions)
	}
	r := detail.Revisions[0]
	if r.Field != "target_milli" || *r.OldMilli != 6000 || *r.NewMilli != 12000 || r.EffectiveOn != "2027-03-01" ||
		r.Reason != "Aim higher" || *r.ByID != w.alex.ID || *r.TrackID != track {
		t.Errorf("the revision reads back as written: %+v", r)
	}
	now := detail.Tracks[0]
	if now.Amounts == nil || now.Amounts.TargetMilli == nil || *now.Amounts.TargetMilli != 12000 {
		t.Fatalf("today the target is 12: %+v", now.Amounts)
	}

	// A day before it took effect, the same goal is scored against 6.
	fractionOn := func(to string) *float64 {
		t.Helper()
		list := read[wire.GoalList](t, w.parent(t), "/api/v1/goals?from=2027-01-01&to="+to)
		for _, g := range list.Goals {
			if g.ID == count.Goal.ID {
				return g.Tracks[0].Fraction
			}
		}
		t.Fatalf("goal %d is not in the list for %s", count.Goal.ID, to)
		return nil
	}
	before, after := fractionOn("2027-02-28"), fractionOn("2027-03-01")
	if before == nil || after == nil || *before != 0.5 || *after != 0.25 {
		t.Errorf("three of 6 the day before the change and three of 12 on it: %v and %v", before, after)
	}

	// A kid who may not manage the goal is not told who sees it; the revision
	// holds a number and is sent to whoever sees the goal.
	if got := read[wire.GoalDetail](t, w.env.AsPerson(t, w.finn.ID), path); got.SeenBy != nil || len(got.Revisions) != 1 {
		t.Errorf("a kid reads the revision and not who sees the goal: %+v %+v", got.SeenBy, got.Revisions)
	}
}

func TestASkippedWeekHasItsOwnMark(t *testing.T) {
	t.Parallel()
	// Three days a week from Monday 4 January; the second week was missed.
	w := newWorld(t, dates.New(2027, 1, 28))
	habit := goals.AHabit(t, w.db, goals.ForEach(w.wren))
	for _, week := range []int{0, 2} {
		for _, off := range []int{0, 2, 4} {
			goals.Logged(t, w.db, habit.Tracks[0], goals.FixtureDay.AddDays(7*week+off), quantity.Scale)
		}
	}
	path := fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)
	if got := marksOf(read[wire.GoalDetail](t, w.parent(t), path)); !slices.Equal(got, []string{"hit", "missed", "hit"}) {
		t.Fatalf("before the skip: %v", got)
	}

	week := goals.FixtureDay.AddDays(7)
	skip, err := goals.CreateSkip(t.Context(), w.db, goals.SkipRow{
		GoalID: &habit.Goal.ID, FromOn: week, ToOn: week.AddDays(6), Reason: "Camp", CreatedByID: &w.jo.ID,
	}, w.db.Now())
	if err != nil {
		t.Fatal(err)
	}
	detail := read[wire.GoalDetail](t, w.parent(t), path)
	if got := marksOf(detail); !slices.Equal(got, []string{"hit", "skipped", "hit"}) {
		t.Errorf("a skipped week is told apart from a miss: %v", got)
	}
	if len(detail.Skips) != 1 || detail.Skips[0].ID != skip.ID || detail.Skips[0].Kind != "skip" ||
		detail.Skips[0].Reason != "Camp" || *detail.Skips[0].CreatedByID != w.jo.ID || detail.Skips[0].PersonID != nil {
		t.Errorf("the skip is listed on the goal: %+v", detail.Skips)
	}

	// Time away is no goal's row: it reaches the kid's goal and not their sibling's.
	other := goals.AHabit(t, w.db, goals.ForEach(w.finn))
	_, err = goals.CreateAway(t.Context(), w.db, goals.SkipRow{
		PersonID: &w.wren.ID, FromOn: goals.FixtureDay.AddDays(15), ToOn: goals.FixtureDay.AddDays(16),
	}, w.db.Now())
	if err != nil {
		t.Fatal(err)
	}
	// The third week (days 14 to 20) holds the away days, and Wren hit it anyway.
	if got := marksOf(read[wire.GoalDetail](t, w.parent(t), path)); !slices.Equal(got, []string{"hit", "skipped", "skipped"}) {
		t.Errorf("a week with time away in it is skipped whole for a weekly goal: %v", got)
	}
	// Finn's goal has no entries: his second and third weeks are missed, and
	// Wren being away changes nothing for him.
	got := marksOf(read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", other.Goal.ID)))
	if !slices.Equal(got, []string{"missed", "missed", "missed"}) {
		t.Errorf("a sibling's time away does not reach this goal: %v", got)
	}
}

func TestAnEditedEntrySaysSo(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	seeded := w.seededGoals(t)
	miles := seeded["Run 10 miles a week"]
	if miles.ID == 0 {
		t.Fatal("the seed has no weekly miles")
	}
	path := fmt.Sprintf("/api/v1/goals/%d/entries?from=%s&to=%s", miles.ID, "2026-01-01", "2026-12-31")
	edited := 0
	for _, e := range read[wire.GoalEntryList](t, w.parent(t), path).Entries {
		if e.IsEdited {
			edited++
		}
	}
	if edited != 1 {
		t.Errorf("one entry of the seed has a record, and %d say so", edited)
	}
	all := 0
	for _, e := range read[wire.GoalEntryList](t, w.parent(t), "/api/v1/goal-entries?"+thisYear).Entries {
		if e.IsEdited {
			all++
		}
	}
	if all != 1 {
		t.Errorf("on the list across goals too: %d", all)
	}
}

func TestTheSeedHoldsWhatPhaseFiveAdds(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	by := map[string]wire.GoalDetail{}
	for _, g := range w.seededGoals(t) {
		by[g.Title] = read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.ID))
	}
	miles := by["Run 10 miles a week"]
	if len(miles.Revisions) != 1 || miles.Revisions[0].Field != "target_milli" || *miles.Revisions[0].OldMilli != 8000 {
		t.Errorf("a target revision dated mid-life: %+v", miles.Revisions)
	}
	water := by["Water the garden twice a week"]
	if !slices.Contains(marksOf(water), "skipped") || len(water.Skips) != 1 || water.Skips[0].Kind != "skip" {
		t.Errorf("one skipped week: %v %+v", marksOf(water), water.Skips)
	}
	if slices.Contains(marksOf(by["Practice piano"]), "skipped") == false {
		t.Errorf("Finn's week away skips his goal: %v", marksOf(by["Practice piano"]))
	}
	if slices.Contains(marksOf(by["Read 12 books"]), "skipped") {
		t.Errorf("a shared goal is untouched by one kid's week away: %v", marksOf(by["Read 12 books"]))
	}
	for title, g := range by {
		if g.SeenBy == nil {
			t.Errorf("%s: a parent is told who sees a goal", title)
		}
	}
}

func TestWhoSeesAGoalIsWorkedOutFromTheRules(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 3, 10))
	open := goals.ACount(t, w.db, goals.ForEach(w.finn))
	parents := goals.ACount(t, w.db, goals.ForEach(w.finn))
	finns := goals.ACount(t, w.db, goals.ForEach(w.finn))
	w.forParents(t, goals.GoalThing(parents.Goal.ID))
	if err := w.db.VisibilityPut(t.Context(), store.VisibilityRule{
		Thing: goals.GoalThing(finns.Goal.ID), Audience: store.AudiencePeople, PersonIDs: []int64{w.finn.ID},
	}); err != nil {
		t.Fatal(err)
	}
	for goal, want := range map[int64]wire.GoalSeenBy{
		open.Goal.ID:    {Audience: "everyone"},
		parents.Goal.ID: {Audience: "parents"},
		finns.Goal.ID:   {Audience: "people", PersonIDs: []int64{w.finn.ID}},
	} {
		got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", goal)).SeenBy
		if got == nil || got.Audience != want.Audience || !slices.Equal(got.PersonIDs, want.PersonIDs) {
			t.Errorf("goal %d: %+v, want %+v", goal, got, want)
		}
	}
	if got := read[wire.GoalDetail](t, w.wall(t), fmt.Sprintf("/api/v1/goals/%d", open.Goal.ID)); got.SeenBy != nil {
		t.Errorf("the bare wall is not told who sees a goal: %+v", got.SeenBy)
	}
}
