package goals

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/home"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// definitionFor reads a made goal back through the queries and builds its
// definition as a request would, with the default settings.
func definitionFor(t *testing.T, db *store.DB, made madeGoal, typ types.Type) score.Definition {
	t.Helper()
	row, err := getGoal(t.Context(), db, made.Goal.ID)
	if err != nil {
		t.Fatal(err)
	}
	steps, err := listSteps(t.Context(), db, []int64{row.ID})
	if err != nil {
		t.Fatal(err)
	}
	containers, err := listContainers(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	v := &view{tree: newContainerTree(containers), set: defaults()}
	d, err := definitionOf(row, steps, typ, v)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// registry is the built-in registry, as New builds it.
func registry(t *testing.T) *types.Registry {
	t.Helper()
	r, err := types.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestADefinitionIsBuiltFromTheGoalsOwnColumns(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	reg := registry(t)

	// A count whose counting and step are not its type's: the columns win.
	count := aCount(t, db, with(func(g *goalRow) { g.Counting, g.StepMilli = "days", quantity.Scale/4 }))
	d := definitionFor(t, db, count, reg.For("count", score.ShapeTotal))
	if d.Counting != score.CountDays || d.Step != quantity.Scale/4 {
		t.Errorf("counting %q step %d, want the columns' days and %d", d.Counting, d.Step, quantity.Scale/4)
	}
	if d.Shape != score.ShapeTotal || d.Frame != score.FrameYear || d.Rhythm != score.RhythmMonth ||
		d.StartOn != dates.New(2027, 1, 1) || d.DueOn != dates.New(2027, 12, 31) {
		t.Errorf("definition %+v does not hold the goal's columns", d)
	}
	if d.Slide != (score.Slide{PushAfter: 2, BehindAfter: 3}) {
		t.Errorf("slide %+v, want the settings' defaults", d.Slide)
	}

	// A type no registry has scores by its columns all the same.
	gone := aHabit(t, db, with(func(g *goalRow) { g.TypeKey = "nobody.anything" }))
	typ := reg.For("nobody.anything", score.ShapeTotal)
	d = definitionFor(t, db, gone, typ)
	if d.Counting != score.CountDays || d.Period != score.PeriodWeek || d.Step != quantity.Scale {
		t.Errorf("a goal whose type has gone reads %+v, want its own columns", d)
	}
}

func TestCatchUpNeedsTheSwitchAndTheType(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	countType := registry(t).For("count", score.ShapeTotal)
	// The schema allows the switch only on an amount kept up every period.
	repeatingSum := with(func(g *goalRow) { g.Counting = "sum" })
	if !countType.CatchUp {
		t.Fatal("the count type no longer offers catching up; this test needs one that does")
	}
	noCatchUp := countType
	noCatchUp.CatchUp = false

	for _, tc := range []struct {
		name     string
		switched bool
		typ      types.Type
		want     bool
	}{
		{"switch on, type allows", true, countType, true},
		{"switch on, type does not", true, noCatchUp, false},
		{"switch off, type allows", false, countType, false},
		{"switch off, type does not", false, noCatchUp, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			goal := aHabit(t, db, repeatingSum, with(func(g *goalRow) { g.IsCatchUp = tc.switched }))
			if got := definitionFor(t, db, goal, tc.typ).CatchUp; got != tc.want {
				t.Errorf("CatchUp is %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAListIsWeekBoundOnlyWhenEveryStepHasAWeek(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	typ := registry(t).For("checklist", score.ShapeSteps)
	week := fixtureDay
	steps := func(list ...newStep) goalOpt { return func(s *goalSpec) { s.steps = list } }

	for _, tc := range []struct {
		name  string
		steps []newStep
		want  bool
	}{
		{"every step has a week", []newStep{
			{Title: "Week one", SortOrder: 1, WeekOf: week},
			{Title: "Week two", SortOrder: 2, WeekOf: week.AddDays(7)},
		}, true},
		{"one step has none", []newStep{
			{Title: "Week one", SortOrder: 1, WeekOf: week},
			{Title: "Some time", SortOrder: 2},
		}, false},
		{"a gate with no week beside dated steps", []newStep{
			{Title: "Week one", SortOrder: 1, WeekOf: week},
			{Title: "Check in", SortOrder: 2, IsGate: true},
		}, true},
		{"no steps", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			goal := aChecklist(t, db, steps(tc.steps...))
			if got := definitionFor(t, db, goal, typ).WeekBound; got != tc.want {
				t.Errorf("WeekBound is %v, want %v", got, tc.want)
			}
		})
	}
}

func TestScoreUntilIsTheEarlierOfClosedAndPutAway(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	typ := registry(t).For("habit", score.ShapeTotal)
	march, may := dates.New(2027, 3, 1), dates.New(2027, 5, 1)

	for _, tc := range []struct {
		name    string
		closed  dates.Date
		putAway dates.Date
		want    dates.Date
	}{
		{"neither", dates.Date{}, dates.Date{}, dates.Date{}},
		{"closed only", march, dates.Date{}, march},
		{"put away only", dates.Date{}, may, may},
		{"closed first", march, may, march},
		{"put away first", may, march, march},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var opts []containerOpt
			if !tc.putAway.IsZero() {
				opts = append(opts, putAwayOn(tc.putAway))
			}
			c := aContainer(t, db, opts...)
			goalOpts := []goalOpt{placedIn(c)}
			if !tc.closed.IsZero() {
				goalOpts = append(goalOpts, closedOn(tc.closed, "reached"))
			}
			goal := aHabit(t, db, goalOpts...)
			if got := definitionFor(t, db, goal, typ).ScoreUntil; got != tc.want {
				t.Errorf("ScoreUntil is %v, want %v", got, tc.want)
			}
		})
	}
}

// TestAWriteFindsOnlyWhatTheCallerMaySee is the helpers every write begins
// with: a thing the caller may not see answers as one that does not exist.
func TestAWriteFindsOnlyWhatTheCallerMaySee(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	fam := aFamily(t, db)
	s := New(home.Deps{DB: db, Clock: clock.Fixed(time.Date(2027, 3, 10, 12, 0, 0, 0, time.UTC)), Log: slog.New(slog.DiscardHandler)})

	open := aCount(t, db, forEach(fam.finn), placedIn(aContainer(t, db, named("Open"))))
	closedBox := aContainer(t, db, named("For the parents"))
	hidden := aCount(t, db, forEach(fam.finn), placedIn(closedBox))
	entry := logged(t, db, hidden.Tracks[0], fixtureDay, quantity.Scale)
	for _, thing := range []string{containerThing(closedBox.ID)} {
		if err := db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: thing, Audience: store.AudienceParents}); err != nil {
			t.Fatal(err)
		}
	}

	as := func(p auth.Principal) (context.Context, *view) {
		t.Helper()
		ctx := auth.With(t.Context(), auth.Identity{Principal: p})
		v, err := s.open(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return ctx, v
	}
	parent := auth.Principal{Kind: auth.KindPIN, PersonID: fam.alex.ID, Role: auth.RoleParent}
	kid := auth.Principal{Kind: auth.KindPIN, PersonID: fam.finn.ID, Role: auth.RoleKid}

	ctx, v := as(parent)
	if g, err := s.findGoal(ctx, db, v, hidden.Goal.ID); err != nil || g.ID != hidden.Goal.ID {
		t.Errorf("a parent finds the goal: %+v, %v", g, err)
	}
	if c, err := s.findContainer(ctx, db, v, closedBox.ID); err != nil || c.ID != closedBox.ID {
		t.Errorf("a parent finds the container: %+v, %v", c, err)
	}
	found, err := s.findEntry(ctx, db, v, entry.ID)
	if err != nil || found.entry.ID != entry.ID || found.goal.ID != hidden.Goal.ID || found.track.ID != hidden.Tracks[0].ID {
		t.Errorf("a parent finds the entry with its goal and track: %+v, %v", found, err)
	}

	ctx, v = as(kid)
	if _, err := s.findGoal(ctx, db, v, open.Goal.ID); err != nil {
		t.Errorf("a kid finds what everyone sees: %v", err)
	}
	for name, err := range map[string]error{
		"a goal in a container for parents": func() error { _, err := s.findGoal(ctx, db, v, hidden.Goal.ID); return err }(),
		"that container":                    func() error { _, err := s.findContainer(ctx, db, v, closedBox.ID); return err }(),
		"an entry of that goal":             func() error { _, err := s.findEntry(ctx, db, v, entry.ID); return err }(),
		"a goal that does not exist":        func() error { _, err := s.findGoal(ctx, db, v, 999999); return err }(),
		"a container that does not exist":   func() error { _, err := s.findContainer(ctx, db, v, 999999); return err }(),
		"an entry that does not exist":      func() error { _, err := s.findEntry(ctx, db, v, 999999); return err }(),
	} {
		if !errors.Is(err, store.ErrNotFound) {
			t.Errorf("%s is not found: %v", name, err)
		}
	}

	wall, err := s.bareWall(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !wall.Can(true, goalThing(open.Goal.ID)) || wall.Can(true, containerThing(closedBox.ID)) {
		t.Error("the bare wall sees the open goal and not the parents' container")
	}
}
