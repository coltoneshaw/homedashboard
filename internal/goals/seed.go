package goals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The development seed (07-backend-and-api.md section 14): sample containers,
// goals and entries that put every screen of Goals to work. They are rows a
// parent could have made, written the way a parent's would be, and none of
// them is a starter the app ships with: a household that runs no seed starts
// with nothing.
//
// Every day is from env.Day or env.Today and every instant from env.At, so
// the seed is the same whenever it is run at the same clock. People are found
// by role and order, never by name: the first and second parent and the
// first and second kid, whom the design documents call Alex, Jo, Fi and
// Wren. Every name, target and value is made up.

// seedFamily is the four people the seed puts on goals, by role and order.
type seedFamily struct {
	alex, jo, fi, wren int64
}

// seedWriter writes the seed's rows inside one transaction. The first error
// is kept and every later write is skipped, so the seed reads as a list.
type seedWriter struct {
	tx     store.Tx
	env    *seed.Env
	fam    seedFamily
	setUp  time.Time        // when the containers were made
	offers []home.GoalOffer // what the modules offer to read a goal from
	locked []string         // goal things locked to the parents, as their offer's audience is
	err    error
}

// seedGoal is a goal the seed makes: its row, where it goes, and who it is
// for. With no owners it is the household's.
type seedGoal struct {
	row        goalRow
	in         containerRow
	owners     []int64
	supporters []int64
	each       bool // each owner has a number of their own; otherwise one shared
	start      *quantity.Quantity
	target     *quantity.Quantity
	steps      []newStep
}

// Seed writes the sample goals. It needs at least two parents and two kids.
// It makes the service a modules.Seeder.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	fam, err := seedPeople(ctx, env.DB)
	if err != nil {
		return err
	}
	var parentsOnly containerRow
	var surprises madeGoal
	err = env.DB.InTx(ctx, func(tx store.Tx) error {
		w := &seedWriter{tx: tx, env: env, fam: fam, setUp: env.At(env.Day(-7*61), 20, 0), offers: s.offersInCode()}
		parentsOnly, surprises = w.write(ctx)
		if w.err != nil {
			return w.err
		}
		// Locked as the offer says, the way kit.Show writes it on a real add.
		for _, thing := range w.locked {
			rule := store.VisibilityRule{Thing: thing, Audience: store.AudienceParents, Locked: true}
			if err := store.VisibilityShowTx(ctx, tx, rule); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("goals: seed: %w", err)
	}
	// Shown to the parents only: a whole container, and one goal inside a
	// container everyone sees. A goal's thing is its series'.
	for _, thing := range []string{containerThing(parentsOnly.ID), goalThing(surprises.Goal.SeriesID)} {
		if err := env.DB.VisibilityPut(ctx, store.VisibilityRule{Thing: thing, Audience: store.AudienceParents}); err != nil {
			return fmt.Errorf("goals: seed: %w", err)
		}
	}
	return nil
}

// seedPeople finds the first and second parent and the first and second kid
// among the active people, in household order.
func seedPeople(ctx context.Context, db *store.DB) (seedFamily, error) {
	people, err := db.PeopleList(ctx, true)
	if err != nil {
		return seedFamily{}, fmt.Errorf("goals: seed: %w", err)
	}
	var parents, kids []int64
	for i := range people {
		switch people[i].Role {
		case auth.RoleParent:
			parents = append(parents, people[i].ID)
		case auth.RoleKid:
			kids = append(kids, people[i].ID)
		}
	}
	if len(parents) < 2 || len(kids) < 2 {
		return seedFamily{}, errors.New("goals: seed: the sample goals need two parents and two kids, and the household has fewer")
	}
	return seedFamily{alex: parents[0], jo: parents[1], fi: kids[0], wren: kids[1]}, nil
}

// write makes every container, goal and entry. It returns the container and
// the goal that are then shown to the parents only.
func (w *seedWriter) write(ctx context.Context) (parentsOnly containerRow, surprises madeGoal) {
	env, f := w.env, w.fam
	today := env.Today
	year := today.Year
	day := env.Day

	// The year: a top container for what the family wants out of it, with its
	// dates and a note. A pillar is named for what it is about, never a year.
	theYear := w.container(ctx, newContainer{
		Name: "Family life", Note: "More weekends outside, and a chapter before bed.",
		StartOn: dates.New(year, time.January, 1), EndOn: dates.New(year, time.December, 31), SortOrder: 1,
	})
	outside := w.container(ctx, newContainer{ParentID: &theYear.ID, Name: "Getting outside", SortOrder: 1})
	withKids := w.container(ctx, newContainer{ParentID: &outside.ID, Name: "Time with the kids", SortOrder: 1})
	trips := w.container(ctx, newContainer{Name: "Trips", SortOrder: 2})
	w.container(ctx, newContainer{Name: "Someday", Note: "Nothing here yet.", SortOrder: 3})
	putAway := today.AddDays(-120)
	summer := w.container(ctx, newContainer{
		Name: "Summer", StartOn: putAway.AddDays(-91), EndOn: putAway, SortOrder: 4, PutAwayOn: putAway,
	})
	parentsOnly = w.container(ctx, newContainer{Name: "For the parents", SortOrder: 5})

	// In the year itself.
	books := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.alex, f.jo}, target: w.whole(12), row: goalRow{
		Title: "Read 12 books", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "books",
		Frame: "year", StartOn: dates.New(year, time.January, 1), DueOn: dates.New(year, time.December, 31), Rhythm: "month",
	}})
	for i, d := 0, dates.New(year, time.January, 26); !d.After(today); i, d = i+1, d.AddDays(30) {
		doer := []int64{f.alex, f.jo}[i%2]
		w.log(ctx, books, 0, d, quantity.Whole(1), &doer, doer)
	}
	// Judged by the quarter until March, by the month since.
	w.do(func() error {
		on := dates.New(year, time.March, 1)
		return reviseRhythm(ctx, w.tx, books.Goal.ID, "quarter", on, &f.jo, w.madeAt(on))
	})

	trips4 := w.goal(ctx, seedGoal{
		in: theYear, owners: []int64{f.alex, f.jo, f.fi, f.wren}, target: w.whole(4), row: goalRow{
			Title: "Four family day trips", ShortTitle: "Day trips", TypeKey: "count", Shape: "total",
			Direction: "at_least", Counting: "sum", UnitKind: "count", UnitLabel: "trips",
			Frame: "year", StartOn: dates.New(year, time.January, 1), DueOn: dates.New(year, time.December, 31),
			Rhythm: "quarter",
		},
	})
	for i, month := range []time.Month{time.January, time.April, time.July, time.October} {
		doer := []int64{f.fi, f.wren}[i%2]
		w.log(ctx, trips4, 0, dates.New(year, month, 1).AddDays(40), quantity.Whole(1), &doer, f.jo)
	}

	// Fixed days: Monday, Wednesday and Friday. Last week's Wednesday was missed.
	piano := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.fi}, supporters: []int64{f.jo}, target: w.whole(3), row: goalRow{
		Title: "Practice piano", TypeKey: "habit", Shape: "total", Direction: "at_least", Counting: "days",
		UnitKind: "count", UnitLabel: "times",
		Frame: "repeating", StartOn: day(-28), Period: "week", Weekdays: 1 | 4 | 16, Rhythm: "each",
	}})
	for k := 4; k >= 0; k-- {
		for _, off := range []int{0, 2, 4} {
			if k == 1 && off == 2 {
				continue
			}
			w.log(ctx, piano, 0, day(-7*k+off), quantity.Scale, &f.fi, f.jo)
		}
	}

	// The household's: every entry credits nobody and says who typed it in.
	dinner := w.goal(ctx, seedGoal{in: theYear, target: w.whole(5), row: goalRow{
		Title: "Dinner at the table, 5 a week", ShortTitle: "Dinner together", TypeKey: "habit", Shape: "total",
		Direction: "at_least", Counting: "days", UnitKind: "count", UnitLabel: "dinners",
		Frame: "repeating", StartOn: day(-42), Period: "week", Rhythm: "week",
	}})
	for k := 6; k >= 0; k-- {
		for off := range 5 {
			w.log(ctx, dinner, 0, day(-7*k+off), quantity.Scale, nil, []int64{f.alex, f.jo}[off%2])
		}
	}

	// A daily count, done for today.
	pages := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.wren}, target: w.whole(20), row: goalRow{
		Title: "Read 20 pages a day", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "pages",
		Frame: "repeating", StartOn: day(-14), Period: "day", Rhythm: "day",
	}})
	for d := day(-14); !d.After(today); d = d.AddDays(1) {
		w.log(ctx, pages, 0, d, quantity.Whole(20), &f.wren, f.wren)
	}

	// Made today: nothing logged yet.
	w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.fi}, target: w.whole(10), row: goalRow{
		Title: "Learn ten knots", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "knots",
		Frame: "by_date", StartOn: today, DueOn: today.AddDays(56), Rhythm: "week",
	}})

	// Shown to the parents only, in a container everyone sees.
	surprises = w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.alex, f.jo}, row: goalRow{
		Title: "Plan the birthday surprises", TypeKey: "checklist", Shape: "steps", UnitKind: "none",
		Frame: "by_date", StartOn: day(-10), DueOn: today.AddDays(40), Rhythm: "each",
	}, steps: []newStep{
		{Title: "Book the bowling lanes", SortOrder: 1},
		{Title: "Order the cake", SortOrder: 2},
		{Title: "Wrap the presents", SortOrder: 3},
	}})
	w.tick(ctx, surprises, 0, day(-3), &f.jo, f.jo)
	w.tick(ctx, surprises, 1, day(-1), &f.alex, f.alex)

	// A series: a closed count and the goal that does it again.
	bread := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.jo}, target: w.whole(6), row: goalRow{
		Title: "Bake six kinds of bread", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "kinds",
		Frame: "by_date", StartOn: day(-140), DueOn: day(-56), Rhythm: "whole",
		ClosedOn: day(-68), Outcome: "reached",
	}})
	for i := 1; i <= 6; i++ {
		w.log(ctx, bread, 0, day(-140+12*i), quantity.Whole(1), &f.jo, f.jo)
	}
	again := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.jo}, target: w.whole(6), row: goalRow{
		Title: "Bake six kinds of bread", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "kinds",
		Frame: "by_date", StartOn: day(-49), DueOn: today.AddDays(63), Rhythm: "whole",
		ContinuesGoalID: &bread.Goal.ID, ContinuesKind: "repeat",
	}})
	w.log(ctx, again, 0, day(-40), quantity.Whole(1), &f.jo, f.jo)
	w.log(ctx, again, 0, day(-20), quantity.Whole(1), &f.jo, f.jo)

	// Dropped.
	juggle := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.fi}, row: goalRow{
		Title: "Learn to juggle", TypeKey: "checklist", Shape: "steps", UnitKind: "none",
		Frame: "by_date", StartOn: day(-80), DueOn: day(10), Rhythm: "each",
		ClosedOn: day(-20), Outcome: "dropped",
	}, steps: []newStep{{Title: "Juggle two balls", SortOrder: 1}, {Title: "Juggle three balls", SortOrder: 2}}})
	w.tick(ctx, juggle, 0, day(-60), &f.fi, f.alex)

	// Replaced, and the goal that replaced it.
	pullUps := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.alex}, start: w.whole(2), target: w.whole(10), row: goalRow{
		Title: "Do 10 pull-ups", TypeKey: "measure", Shape: "level", Aggregate: "best",
		UnitKind: "count", UnitLabel: "pull-ups",
		Frame: "by_date", StartOn: day(-90), DueOn: day(30), Rhythm: "month",
		ClosedOn: day(-35), Outcome: "replaced",
	}})
	w.log(ctx, pullUps, 0, day(-80), quantity.Whole(2), &f.alex, f.alex)
	w.log(ctx, pullUps, 0, day(-60), quantity.Whole(3), &f.alex, f.alex)
	fewer := w.goal(ctx, seedGoal{in: theYear, owners: []int64{f.alex}, start: w.whole(3), target: w.whole(5), row: goalRow{
		Title: "Do 5 pull-ups", TypeKey: "measure", Shape: "level", Aggregate: "best",
		UnitKind: "count", UnitLabel: "pull-ups",
		Frame: "by_date", StartOn: day(-35), DueOn: today.AddDays(56), Rhythm: "month",
		ContinuesGoalID: &pullUps.Goal.ID, ContinuesKind: "replacement",
	}})
	w.log(ctx, fewer, 0, day(-21), quantity.Whole(4), &f.alex, f.alex)

	// Archived.
	archived := env.At(day(-38), 20, 0)
	garage := w.goal(ctx, seedGoal{in: theYear, row: goalRow{
		Title: "Tidy the garage", TypeKey: "checklist", Shape: "steps", UnitKind: "none",
		Frame: "by_date", StartOn: day(-90), DueOn: day(-40), Rhythm: "each",
		ArchivedAt: &archived,
	}, steps: []newStep{{Title: "Sort the shelves", SortOrder: 1}, {Title: "Take the boxes away", SortOrder: 2}}})
	w.tick(ctx, garage, 0, day(-70), nil, f.alex)

	w.gettingOutside(ctx, outside)
	w.timeWithTheKids(ctx, withKids)
	w.trips(ctx, trips)
	w.summer(ctx, summer)

	// The parents' own container.
	dateNight := w.goal(ctx, seedGoal{in: parentsOnly, owners: []int64{f.alex, f.jo}, target: w.whole(1), row: goalRow{
		Title: "Date night once a month", ShortTitle: "Date night", TypeKey: "habit", Shape: "total",
		Direction: "at_least", Counting: "days", UnitKind: "count", UnitLabel: "nights",
		Frame: "repeating", StartOn: today.MonthStart().AddMonths(-5), Period: "month", Rhythm: "month",
	}})
	for m := 5; m >= 0; m-- {
		doer := []int64{f.alex, f.jo}[m%2]
		w.log(ctx, dateNight, 0, today.MonthStart().AddMonths(-m).AddDays(11), quantity.Scale, &doer, doer)
	}

	w.offered(ctx, parentsOnly)
	return parentsOnly, surprises
}

// gettingOutside fills "Getting outside": one person's goals, a goal each, a
// catch-up, every streak, a goal behind and one overdue, one done, and one
// that runs two years.
func (w *seedWriter) gettingOutside(ctx context.Context, in containerRow) {
	f, day, today := w.fam, w.env.Day, w.env.Today

	// One person's, by the week, with one missed week eight weeks back: the
	// streak restarted.
	miles := w.goal(ctx, seedGoal{in: in, owners: []int64{f.alex}, target: w.whole(10), row: goalRow{
		Title: "Run 10 miles a week", ShortTitle: "Weekly miles", TypeKey: "count", Shape: "total",
		Direction: "at_least", Counting: "sum", UnitKind: "count", UnitLabel: "miles",
		Frame: "repeating", StartOn: day(-63), Period: "week", Rhythm: "week",
	}})
	for k := 9; k >= 0; k-- {
		w.log(ctx, miles, 0, day(-7*k+1), quantity.Whole(4), &f.alex, f.alex)
		if k == 8 {
			continue
		}
		w.log(ctx, miles, 0, day(-7*k+3), quantity.Whole(3), &f.alex, f.alex)
		w.log(ctx, miles, 0, day(-7*k+5), quantity.Whole(3), &f.alex, f.alex)
	}
	// The target was 8 a week until four weeks ago.
	w.do(func() error {
		was := slices.Clone(miles.Tracks)
		was[0].TargetMilli = w.whole(8)
		return reviseTargets(ctx, w.tx, miles.Goal.ID, was, miles.Tracks, day(-28), &f.alex, w.madeAt(day(-28)))
	})

	// Catch-up: two weeks ago ended 6 short, and last week was 7 over.
	walk := w.goal(ctx, seedGoal{in: in, owners: []int64{f.jo}, target: w.whole(15), row: goalRow{
		Title: "Walk 15 miles a week", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "miles",
		Frame: "repeating", StartOn: day(-35), Period: "week", Rhythm: "week", IsCatchUp: true,
	}})
	for k := 5; k >= 0; k-- {
		amounts := []int64{5, 5, 5}
		switch k {
		case 2:
			amounts = []int64{5, 4}
		case 1:
			amounts = []int64{6, 8, 8}
		}
		for i, n := range amounts {
			w.log(ctx, walk, 0, day(-7*k+2*i), quantity.Whole(n), &f.jo, f.jo)
		}
	}
	// Next week is skipped: Jo is away for work.
	w.skip(ctx, skipRow{
		GoalID: walk.Goal.ID, PersonID: &f.jo, FromOn: day(7), ToOn: day(13), Kind: "skip",
		Reason: "Away for work", CreatedByID: &f.alex,
	})

	// A goal each: one number for each kid, the best reading counting.
	plank := w.goal(ctx, seedGoal{
		in: in, owners: []int64{f.fi, f.wren}, each: true, start: w.whole(30), target: w.whole(90),
		row: goalRow{
			Title: "Plank hold", TypeKey: "measure", Shape: "level", Aggregate: "best",
			UnitKind: "duration", UnitLabel: "sec",
			Frame: "by_date", StartOn: day(-28), DueOn: day(92), Rhythm: "month",
		},
	})
	fiBest, wrenBest := []int64{32, 40, 47, 55, 60}, []int64{28, 35, 41, 44, 50}
	for i, k := 0, 4; k >= 0; i, k = i+1, k-1 {
		w.log(ctx, plank, 0, day(-7*k+1), quantity.Whole(fiBest[i]), &f.fi, f.fi)
		w.log(ctx, plank, 1, day(-7*k+1), quantity.Whole(wrenBest[i]), &f.wren, f.wren)
	}
	// A paused gap over half term, and a skip for Fi's sore wrist next week.
	w.skip(ctx, skipRow{GoalID: plank.Goal.ID, FromOn: day(-12), ToOn: day(-9), Kind: "paused"})
	w.skip(ctx, skipRow{
		GoalID: plank.Goal.ID, PersonID: &f.fi, FromOn: day(7), ToOn: day(13), Kind: "skip",
		Reason: "Sore wrist", CreatedByID: &f.jo,
	})

	// Begun more than a year ago, kept every week since, with no end date:
	// a streak across a 1 January.
	swim := w.goal(ctx, seedGoal{in: in, owners: []int64{f.jo}, target: w.whole(1), row: goalRow{
		Title: "Swim once a week", TypeKey: "habit", Shape: "total", Direction: "at_least", Counting: "days",
		UnitKind: "count", UnitLabel: "times",
		Frame: "repeating", StartOn: day(-7 * 60), Period: "week", Rhythm: "week",
	}})
	for k := 60; k >= 0; k-- {
		w.log(ctx, swim, 0, day(-7*k+1), quantity.Scale, &f.jo, f.jo)
	}

	// Behind: three weeks missed in a row.
	stretch := w.goal(ctx, seedGoal{in: in, owners: []int64{f.alex}, target: w.whole(3), row: goalRow{
		Title: "Stretch three times a week", ShortTitle: "Stretch", TypeKey: "habit", Shape: "total",
		Direction: "at_least", Counting: "days", UnitKind: "count", UnitLabel: "times",
		Frame: "repeating", StartOn: day(-42), Period: "week", Rhythm: "week",
	}})
	for k := 6; k >= 0; k-- {
		offs := []int{0}
		if k >= 4 {
			offs = []int{0, 2, 4}
		}
		for _, off := range offs {
			w.log(ctx, stretch, 0, day(-7*k+off), quantity.Scale, &f.alex, f.alex)
		}
	}

	// Shared by the kids only, and past its end date: overdue.
	stones := w.goal(ctx, seedGoal{in: in, owners: []int64{f.fi, f.wren}, target: w.whole(8), row: goalRow{
		Title: "Paint 8 garden stones", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "stones",
		Frame: "by_date", StartOn: day(-60), DueOn: day(-10), Rhythm: "whole",
	}})
	for i, off := range []int{-55, -48, -40, -33, -25} {
		doer := []int64{f.fi, f.wren}[i%2]
		w.log(ctx, stones, 0, day(off), quantity.Whole(1), &doer, doer)
	}

	// Done: the target reached before the end date, and not closed.
	bulbs := w.goal(ctx, seedGoal{in: in, owners: []int64{f.jo}, target: w.whole(20), row: goalRow{
		Title: "Plant 20 bulbs", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "bulbs",
		Frame: "by_date", StartOn: day(-30), DueOn: today.AddDays(30), Rhythm: "whole",
	}})
	for _, e := range []struct{ off, n int }{{-25, 8}, {-18, 7}, {-11, 5}} {
		w.log(ctx, bulbs, 0, day(e.off), quantity.Whole(int64(e.n)), &f.jo, f.jo)
	}

	// A long goal: it ends two years from today.
	fiveK := w.goal(ctx, seedGoal{
		in: in, owners: []int64{f.alex}, start: w.whole(34), target: w.whole(28),
		row: goalRow{
			Title: "Run 5 km in 28 minutes", ShortTitle: "5 km time", TypeKey: "measure", Shape: "level",
			Aggregate: "latest", UnitKind: "duration", UnitLabel: "min",
			Frame: "by_date", StartOn: day(-21), DueOn: dates.New(today.Year+2, today.Month, today.Day), Rhythm: "quarter",
		},
	})
	w.log(ctx, fiveK, 0, day(-20), quantity.Whole(34), &f.alex, f.alex)
	w.log(ctx, fiveK, 0, day(-6), quantity.Whole(32), &f.alex, f.alex)
}

// timeWithTheKids fills the third level: one habit for each kid, one kept up
// and one with the last two weeks missed.
func (w *seedWriter) timeWithTheKids(ctx context.Context, in containerRow) {
	f, day := w.fam, w.env.Day
	bike := w.goal(ctx, seedGoal{in: in, owners: []int64{f.fi}, supporters: []int64{f.alex}, target: w.whole(2), row: goalRow{
		Title: "Bike to the park", TypeKey: "habit", Shape: "total", Direction: "at_least", Counting: "days",
		UnitKind: "count", UnitLabel: "times",
		Frame: "repeating", StartOn: day(-28), Period: "week", Rhythm: "week",
	}})
	ball := w.goal(ctx, seedGoal{in: in, owners: []int64{f.wren}, supporters: []int64{f.jo}, target: w.whole(2), row: goalRow{
		Title: "Kick a ball in the park", ShortTitle: "Kick a ball", TypeKey: "habit", Shape: "total",
		Direction: "at_least", Counting: "days", UnitKind: "count", UnitLabel: "times",
		Frame: "repeating", StartOn: day(-28), Period: "week", Rhythm: "week",
	}})
	for k := 4; k >= 0; k-- {
		for _, off := range []int{1, 5} {
			w.log(ctx, bike, 0, day(-7*k+off), quantity.Scale, &f.fi, f.alex)
			if k >= 3 {
				w.log(ctx, ball, 0, day(-7*k+off), quantity.Scale, &f.wren, f.jo)
			}
		}
	}
}

// trips fills "Trips": a household checklist with a step only a parent
// ticks, the countdown to the trip, and a count repeating by the year.
func (w *seedWriter) trips(ctx context.Context, in containerRow) {
	f, day, today := w.fam, w.env.Day, w.env.Today
	ready := w.goal(ctx, seedGoal{in: in, row: goalRow{
		Title: "Get ready for the camping trip", ShortTitle: "Camping list", TypeKey: "checklist", Shape: "steps",
		UnitKind: "none", Frame: "by_date", StartOn: day(-7), DueOn: today.AddDays(21), Rhythm: "each",
	}, steps: []newStep{
		{Title: "Pack the tent", SortOrder: 1},
		{Title: "Buy marshmallows", SortOrder: 2},
		{Title: "Check the car", SortOrder: 3, IsGate: true},
	}})
	w.tick(ctx, ready, 0, day(-2), nil, f.jo)

	w.goal(ctx, seedGoal{in: in, row: goalRow{
		Title: "Camping trip", TypeKey: "countdown", Shape: "date", UnitKind: "none",
		Frame: "by_date", StartOn: day(-7), DueOn: today.AddDays(21),
	}})

	lastYear := today.Year - 1
	nights := w.goal(ctx, seedGoal{in: in, target: w.whole(3), row: goalRow{
		Title: "Camp out 3 nights a year", ShortTitle: "Nights camping", TypeKey: "count", Shape: "total",
		Direction: "at_least", Counting: "sum", UnitKind: "count", UnitLabel: "nights",
		Frame: "repeating", StartOn: dates.New(lastYear, time.January, 1), Period: "year", Rhythm: "year",
	}})
	for _, d := range []dates.Date{
		dates.New(lastYear, time.July, 10), dates.New(lastYear, time.July, 11), dates.New(lastYear, time.August, 20),
		dates.New(today.Year, time.January, 1).AddDays(150),
	} {
		w.log(ctx, nights, 0, d, quantity.Whole(1), nil, f.alex)
	}
}

// summer fills the put-away container: two goals closed on or before the day
// it was put away, one reached and one missed.
func (w *seedWriter) summer(ctx context.Context, in containerRow) {
	f := w.fam
	from, to := in.StartOn, in.PutAwayOn
	pool := w.goal(ctx, seedGoal{in: in, owners: []int64{f.fi, f.wren}, target: w.whole(10), row: goalRow{
		Title: "Ten trips to the pool", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "trips",
		Frame: "by_date", StartOn: from, DueOn: to, Rhythm: "whole",
		ClosedOn: to.AddDays(-1), Outcome: "reached",
	}})
	for i := range 10 {
		doer := []int64{f.fi, f.wren}[i%2]
		w.log(ctx, pool, 0, from.AddDays(3+8*i), quantity.Whole(1), &doer, f.jo)
	}
	berries := w.goal(ctx, seedGoal{in: in, target: w.whole(6), row: goalRow{
		Title: "Pick 6 buckets of berries", TypeKey: "count", Shape: "total", Direction: "at_least",
		Counting: "sum", UnitKind: "count", UnitLabel: "buckets",
		Frame: "by_date", StartOn: from, DueOn: to, Rhythm: "whole",
		ClosedOn: to, Outcome: "missed",
	}})
	for _, off := range []int{20, 35, 50, 65} {
		w.log(ctx, berries, 0, from.AddDays(off), quantity.Whole(1), nil, f.jo)
	}
}

// container makes a container through createContainer.
func (w *seedWriter) container(ctx context.Context, in newContainer) containerRow {
	if w.err != nil {
		return containerRow{}
	}
	made, err := createContainer(ctx, w.tx, in, w.setUp)
	if err != nil {
		w.err = fmt.Errorf("container %q: %w", in.Name, err)
	}
	return made
}

// goal makes a goal through createGoal, made by the first parent the evening
// before it starts (or at midnight, when it starts today): for named people unless it has no owners, with one
// number for each owner or one between them, and none for a countdown.
func (w *seedWriter) goal(ctx context.Context, sg seedGoal) madeGoal {
	if w.err != nil {
		return madeGoal{}
	}
	in := newGoal{Goal: sg.row, Steps: sg.steps}
	g := &in.Goal
	g.ContainerID = sg.in.ID
	g.CreatedByID = &w.fam.alex
	if g.StepMilli == 0 {
		g.StepMilli = quantity.Scale
	}
	g.Audience, g.Tracking = audienceHousehold, "shared"
	if len(sg.owners) > 0 {
		g.Audience = "people"
	}
	if sg.each {
		g.Tracking = trackingEach
	}
	for _, id := range sg.owners {
		in.People = append(in.People, newGoalPerson{PersonID: id, Role: roleOwner})
	}
	for _, id := range sg.supporters {
		in.People = append(in.People, newGoalPerson{PersonID: id, Role: "support"})
	}
	if g.Shape != shapeDate {
		if sg.each {
			for i := range sg.owners {
				in.Tracks = append(in.Tracks, newTrack{PersonID: &sg.owners[i], Start: sg.start, Target: sg.target, SortOrder: i})
			}
		} else {
			in.Tracks = append(in.Tracks, newTrack{Start: sg.start, Target: sg.target})
		}
	}
	made, err := createGoal(ctx, w.tx, in, w.madeAt(g.StartOn))
	if err != nil {
		w.err = fmt.Errorf("goal %q: %w", g.Title, err)
		return made
	}
	return made
}

// log writes one entry on a goal's track: for doer (nil on a household goal,
// which credits nobody), typed in by recorder. A day after today, or before
// the goal began, is passed over, so the seed holds nothing in the future at
// any clock.
func (w *seedWriter) log(ctx context.Context, g madeGoal, track int, on dates.Date, value quantity.Quantity, doer *int64, recorder int64) {
	w.entry(ctx, g, track, nil, on, value, doer, recorder)
}

// tick ticks a step of a list, as log writes an entry.
func (w *seedWriter) tick(ctx context.Context, g madeGoal, step int, on dates.Date, doer *int64, recorder int64) {
	if w.err != nil {
		return
	}
	w.entry(ctx, g, 0, &g.Steps[step].ID, on, quantity.Scale, doer, recorder)
}

// entry is log and tick's one write.
func (w *seedWriter) entry(
	ctx context.Context, g madeGoal, track int, step *int64, on dates.Date, value quantity.Quantity, doer *int64, recorder int64,
) {
	if w.err != nil || on.After(w.env.Today) || on.Before(g.Goal.StartOn) {
		return
	}
	// Typed in that evening, or in the first minute of today for today.
	at := w.env.At(on, 20, 0)
	if on == w.env.Today {
		at = w.env.At(on, 0, 1)
	}
	tr := g.Tracks[track]
	_, err := insertEntry(ctx, w.tx, entryRow{
		GoalID: g.Goal.ID, TrackID: tr.ID, StepID: step, OnDate: on, ValueMilli: value,
		PersonID: doer, RecordedByID: &recorder,
	}, at)
	if err != nil {
		w.err = fmt.Errorf("entry on %q: %w", g.Goal.Title, err)
		return
	}
	// The last few days' check-ins are in the person's log.
	if doer != nil && !on.Before(w.env.Today.AddDays(-seedLogDays)) {
		w.env.Log(kit.SeedEntry(moduleID, at, recorder, checkinLine(g.Goal.ID, g.Goal.SeriesID, g.Goal.Title, *doer)))
	}
}

// seedLogDays is how many days back the seed's check-ins are in the log.
const seedLogDays = 4

// do runs one write unless an earlier one failed, keeping the first error.
func (w *seedWriter) do(write func() error) {
	if w.err == nil {
		w.err = write()
	}
}

// skip writes a skip or a paused gap, made the evening before it starts.
func (w *seedWriter) skip(ctx context.Context, r skipRow) {
	w.do(func() error {
		on := r.FromOn
		if on.After(w.env.Today) {
			on = w.env.Today
		}
		at := w.madeAt(on)
		_, err := insertSkip(ctx, w.tx, r, at)
		return err
	})
}

// offered makes a monthly goal read from the first module offer that adds
// up a person's amounts with nothing to pick and no outside service, as
// miles run do, with hand entries counting beside. Nothing when no module
// offers one. Its rule is the offer's: locked to the parents if it says so.
func (w *seedWriter) offered(ctx context.Context, in containerRow) {
	i := slices.IndexFunc(w.offers, func(o home.GoalOffer) bool {
		return o.Shape == home.GoalShapeTotal && o.Counting == home.GoalCountSum &&
			slices.Contains(o.For, home.GoalForPeople) && len(o.Fields) == 0 &&
			len(o.Integrations) == 0 && o.Hand == home.GoalHandBeside
	})
	if i < 0 {
		return
	}
	o, today, f := w.offers[i], w.env.Today, w.fam
	g := w.goal(ctx, seedGoal{in: in, owners: []int64{f.alex}, target: w.whole(40), row: goalRow{
		Title: o.Label + " each month", ShortTitle: o.Label, TypeKey: o.Key, Shape: o.Shape,
		Direction: o.Direction, Counting: o.Counting, UnitKind: o.Unit.Kind, UnitLabel: o.Unit.Label,
		Decimals: o.Unit.Decimals, Frame: "repeating", StartOn: today.MonthStart().AddMonths(-2),
		Period: "month", Rhythm: "month",
	}})
	w.do(func() error {
		_, err := insertSource(ctx, w.tx, sourceRow{
			GoalID: g.Goal.ID, OfferKey: o.Key, Module: o.Module, Picked: json.RawMessage(`{}`),
			ReadsFrom: g.Goal.StartOn, State: "ok", Hand: o.Hand,
		}, w.madeAt(g.Goal.StartOn))
		return err
	})
	for k := 8; k >= 0; k-- {
		w.log(ctx, g, 0, w.env.Day(-7*k+2), quantity.Whole(5), &f.alex, f.alex)
	}
	if o.Goal == home.OutputGoalLocked {
		w.locked = append(w.locked, goalThing(g.Goal.SeriesID))
	}
}

// madeAt is when something for a day was written: the evening before it, or
// the first minute of today for today, so nothing is written after the
// clock whatever its hour.
func (w *seedWriter) madeAt(on dates.Date) time.Time {
	if on == w.env.Today {
		return w.env.At(on, 0, 0)
	}
	return w.env.At(on.AddDays(-1), 20, 0)
}

// whole is n whole units, for a start or a target.
func (*seedWriter) whole(n int64) *quantity.Quantity {
	q := quantity.Whole(n)
	return &q
}
