package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// kindReplacement is the continues_kind of a goal that replaces another.
const kindReplacement = "replacement"

// continuing makes a goal continue another, by "do again" or by replacing it.
func continuing(prev madeGoal, kind string) goalOpt {
	return with(func(g *goalRow) { g.ContinuesGoalID, g.ContinuesKind = &prev.Goal.ID, kind })
}

func TestSeriesWalk(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	c := aContainer(t, db)

	first := aHabit(t, db, placedIn(c), closedOn(dates.New(2027, 3, 1), "reached"))
	second := aHabit(t, db, placedIn(c), continuing(first, kindRepeat),
		startingOn(dates.New(2027, 3, 1)), closedOn(dates.New(2027, 6, 1), "reached"))
	third := aHabit(t, db, placedIn(c), continuing(second, kindReplacement), startingOn(dates.New(2027, 6, 1)))
	alone := aHabit(t, db, placedIn(c))

	links, err := listGoalLinks(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	places := seriesOf(links)
	for _, tc := range []struct {
		name   string
		goal   madeGoal
		before int64
		after  int64
	}{
		{"the first", first, 0, second.Goal.ID},
		{"the repeat", second, first.Goal.ID, third.Goal.ID},
		{"the replacement", third, second.Goal.ID, 0},
	} {
		got := places[tc.goal.Goal.ID]
		want := seriesPlace{SeriesID: first.Goal.SeriesID, Before: tc.before, After: tc.after}
		if got != want {
			t.Errorf("%s: place %+v, want %+v", tc.name, got, want)
		}
	}
	if got := places[alone.Goal.ID]; got != (seriesPlace{SeriesID: alone.Goal.SeriesID}) {
		t.Errorf("a goal on its own is placed %+v, want a series of its own", got)
	}
}

func TestARepeatIsHandedWhatTheGoalBeforeItCarried(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	s := &Service{deps: home.Deps{DB: db}, types: registry(t)}
	c := aContainer(t, db)
	restart := dates.New(2027, 3, 1)

	// Two habits kept every other day until March, each done again.
	earlier := func() madeGoal {
		g := aHabit(t, db, placedIn(c), closedOn(restart, "reached"))
		for day := fixtureDay; day.Before(restart); day = day.AddDays(2) {
			logged(t, db, g.Tracks[0], day, quantity.Whole(1))
		}
		return g
	}
	counted := aHabit(t, db, placedIn(c), continuing(earlier(), kindRepeat), startingOn(restart))
	fresh := aHabit(t, db, placedIn(c), continuing(earlier(), kindRepeat), startingOn(restart),
		with(func(g *goalRow) { g.StreakFromOn = restart }))

	v := &view{today: dates.New(2027, 3, 10), set: defaults(), tree: newContainerTree([]containerRow{c})}
	loaded, err := s.load(t.Context(), v, []goalRow{counted.Goal, fresh.Goal}, v.today)
	if err != nil {
		t.Fatal(err)
	}

	kept := loaded[0].tracks[0].trk
	if len(kept.Before) == 0 {
		t.Error("a repeat with no fresh streak was handed no marks of the goal before it")
	}
	if want := dates.New(2027, 2, 27); kept.BeforeLastOn != want {
		t.Errorf("handed the last entry day %v, want %v", kept.BeforeLastOn, want)
	}
	if started := loaded[1].tracks[0].trk; len(started.Before) != 0 || !started.BeforeLastOn.IsZero() {
		t.Errorf("a repeat whose streak starts again was handed %d marks and %v", len(started.Before), started.BeforeLastOn)
	}
}
