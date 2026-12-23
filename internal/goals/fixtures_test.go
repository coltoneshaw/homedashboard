package goals

import (
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// The rows every test of the package makes, through createContainer,
// createGoal and insertEntry and nothing else. Each builder takes (t, db) and
// options, fills in made-up defaults, and fails the test on any error. The
// family is made up too: Alex and Jo are the parents, Finn and Wren the kids.

// fixtureDay is the day the fixtures' goals start from when a test does not
// say: a Monday, so a weekly goal's first week is whole.
var fixtureDay = dates.New(2027, 1, 4)

// family is the four people the fixtures put on goals.
type family struct {
	alex, jo, finn, wren store.Person
}

// aFamily makes the four people: the parents first, then the kids.
func aFamily(t *testing.T, db *store.DB) family {
	t.Helper()
	person := func(name, initial, color, role string, order int) store.Person {
		t.Helper()
		p, err := db.PersonCreate(t.Context(), store.PersonParams{
			Name: name, Initial: initial, Color: color, Role: role, SortOrder: order, Active: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	return family{
		alex: person("Alex", "A", "#4c6ef5", "parent", 1),
		jo:   person("Jo", "J", "#e8590c", "parent", 2),
		finn: person("Finn", "F", "#2f9e44", "kid", 3),
		wren: person("Wren", "W", "#ae3ec9", "kid", 4),
	}
}

// containerOpt changes a container before it is made.
type containerOpt func(*newContainer)

// named names a container.
func named(name string) containerOpt { return func(c *newContainer) { c.Name = name } }

// inside puts a container in another.
func inside(parent containerRow) containerOpt {
	return func(c *newContainer) { c.ParentID = &parent.ID }
}

// sortedAt gives a container its place among those beside it.
func sortedAt(order int) containerOpt { return func(c *newContainer) { c.SortOrder = order } }

// putAwayOn makes a container already put away on a day.
func putAwayOn(day dates.Date) containerOpt { return func(c *newContainer) { c.PutAwayOn = day } }

// aContainer makes a top container called "Getting outside" unless the
// options say otherwise.
func aContainer(t *testing.T, db *store.DB, opts ...containerOpt) containerRow {
	t.Helper()
	in := newContainer{Name: "Getting outside"}
	for _, o := range opts {
		o(&in)
	}
	var made containerRow
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		var err error
		made, err = createContainer(t.Context(), tx, in, db.Now())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// goalSpec is a goal being described: its row, then who it is for and its
// numbers, which aGoal turns into people and tracks.
type goalSpec struct {
	goal       goalRow
	container  *containerRow
	owners     []int64 // empty: the household's
	supporters []int64
	shared     bool // the owners share one number
	start      *quantity.Quantity
	target     *quantity.Quantity
	steps      []newStep
}

// goalOpt changes a goal before it is made.
type goalOpt func(*goalSpec)

// placedIn puts a goal in a container. Without it, aGoal makes one.
func placedIn(c containerRow) goalOpt { return func(s *goalSpec) { s.container = &c } }

// forEach makes a goal for named people, each with a number of their own.
func forEach(people ...store.Person) goalOpt {
	return func(s *goalSpec) { s.owners, s.shared = ids(people), false }
}

// sharedBy makes a goal for named people with one number between them.
func sharedBy(people ...store.Person) goalOpt {
	return func(s *goalSpec) { s.owners, s.shared = ids(people), true }
}

// supportedBy adds supporters, who back a goal and have no number on it.
func supportedBy(people ...store.Person) goalOpt {
	return func(s *goalSpec) { s.supporters = append(s.supporters, ids(people)...) }
}

// target sets every track's target.
func target(q quantity.Quantity) goalOpt { return func(s *goalSpec) { s.target = &q } }

// startsAt sets every track's start value.
func startsAt(q quantity.Quantity) goalOpt { return func(s *goalSpec) { s.start = &q } }

// with changes any column of the goal's own row.
func with(change func(g *goalRow)) goalOpt { return func(s *goalSpec) { change(&s.goal) } }

// withoutStart leaves every track's start value unset.
func withoutStart() goalOpt { return func(s *goalSpec) { s.start = nil } }

// startingOn moves a goal's start, and its end by as many days.
func startingOn(day dates.Date) goalOpt {
	return func(s *goalSpec) {
		if !s.goal.DueOn.IsZero() {
			s.goal.DueOn = s.goal.DueOn.AddDays(day.Sub(s.goal.StartOn))
		}
		s.goal.StartOn = day
	}
}

// closedOn closes a goal on a day with an outcome.
func closedOn(day dates.Date, outcome string) goalOpt {
	return func(s *goalSpec) { s.goal.ClosedOn, s.goal.Outcome = day, outcome }
}

// ids is the people's ids, in the order given.
func ids(people []store.Person) []int64 {
	out := make([]int64, len(people))
	for i, p := range people {
		out[i] = p.ID
	}
	return out
}

// aGoal makes a goal from a spec and options: in a new container unless one
// is given, for the household unless people are named, with one track per
// owner or one shared, each with the spec's start and target.
func aGoal(t *testing.T, db *store.DB, spec goalSpec, opts ...goalOpt) madeGoal {
	t.Helper()
	for _, o := range opts {
		o(&spec)
	}
	if spec.container == nil {
		c := aContainer(t, db)
		spec.container = &c
	}
	in := newGoal{Goal: spec.goal, Steps: spec.steps}
	in.Goal.ContainerID = spec.container.ID
	in.Goal.Audience, in.Goal.Tracking = "household", "shared"
	if len(spec.owners) > 0 {
		in.Goal.Audience, in.Goal.Tracking = "people", "each"
		if spec.shared {
			in.Goal.Tracking = "shared"
		}
	}
	for _, id := range spec.owners {
		in.People = append(in.People, newGoalPerson{PersonID: id, Role: "owner"})
	}
	for _, id := range spec.supporters {
		in.People = append(in.People, newGoalPerson{PersonID: id, Role: "support"})
	}
	if in.Goal.Shape != shapeDate {
		track := newTrack{Start: spec.start, Target: spec.target}
		if in.Goal.Tracking == trackingEach {
			for i, id := range spec.owners {
				track.PersonID, track.SortOrder = &id, i
				in.Tracks = append(in.Tracks, track)
			}
		} else {
			in.Tracks = append(in.Tracks, track)
		}
	}
	var made madeGoal
	err := db.InTx(t.Context(), func(tx store.Tx) error {
		var err error
		made, err = createGoal(t.Context(), tx, in, db.Now())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// whole is n whole units, for a target or a value.
func whole(n int64) *quantity.Quantity {
	q := quantity.Whole(n)
	return &q
}

// aCount is twelve books over 2027, paced by the month.
func aCount(t *testing.T, db *store.DB, opts ...goalOpt) madeGoal {
	t.Helper()
	return aGoal(t, db, goalSpec{goal: goalRow{
		Title: "Read twelve books", TypeKey: "count", Shape: "total", Direction: "at_least", Counting: "sum",
		UnitKind: "count", UnitLabel: "books", StepMilli: quantity.Scale,
		Frame: "year", StartOn: dates.New(2027, 1, 1), DueOn: dates.New(2027, 12, 31), Rhythm: "month",
	}, target: whole(12)}, opts...)
}

// aHabit is three days a week, every week.
func aHabit(t *testing.T, db *store.DB, opts ...goalOpt) madeGoal {
	t.Helper()
	return aGoal(t, db, goalSpec{goal: goalRow{
		Title: "Get outside", TypeKey: "habit", Shape: "total", Direction: "at_least", Counting: "days",
		UnitKind: "count", UnitLabel: "times", StepMilli: quantity.Scale,
		Frame: "repeating", StartOn: fixtureDay, Period: "week", Rhythm: "week",
	}, target: whole(3)}, opts...)
}

// aMeasure is a reading from 80 to 75 by the end of June, paced by the month.
func aMeasure(t *testing.T, db *store.DB, opts ...goalOpt) madeGoal {
	t.Helper()
	return aGoal(t, db, goalSpec{goal: goalRow{
		Title: "Ride the long loop faster", TypeKey: "measure", Shape: "level", Aggregate: "latest",
		UnitKind: "duration", UnitLabel: "min", Decimals: 1, StepMilli: quantity.Scale / 10,
		Frame: "by_date", StartOn: fixtureDay, DueOn: dates.New(2027, 6, 30), Rhythm: "month",
	}, start: whole(80), target: whole(75)}, opts...)
}

// aChecklist is a list of two steps, the second a gate, done by the end of
// March.
func aChecklist(t *testing.T, db *store.DB, opts ...goalOpt) madeGoal {
	t.Helper()
	return aGoal(t, db, goalSpec{goal: goalRow{
		Title: "Get ready for the trip", TypeKey: "checklist", Shape: "steps",
		UnitKind: "none", StepMilli: quantity.Scale,
		Frame: "by_date", StartOn: fixtureDay, DueOn: dates.New(2027, 3, 31), Rhythm: "each",
	}, steps: []newStep{
		{Title: "Pack the tent", SortOrder: 1},
		{Title: "Check the car", SortOrder: 2, IsGate: true},
	}}, opts...)
}

// aCountdown is a day to count down to; it has no track.
func aCountdown(t *testing.T, db *store.DB, opts ...goalOpt) madeGoal {
	t.Helper()
	return aGoal(t, db, goalSpec{goal: goalRow{
		Title: "Lake trip", TypeKey: "countdown", Shape: "date", UnitKind: "none", StepMilli: quantity.Scale,
		Frame: "by_date", StartOn: fixtureDay, DueOn: dates.New(2027, 7, 12),
	}}, opts...)
}

// entryOpt changes an entry before it is written.
type entryOpt func(*entryRow)

// enteredBy says who typed an entry in.
func enteredBy(p store.Person) entryOpt { return func(e *entryRow) { e.RecordedByID = &p.ID } }

// doneBy says whose an entry on a shared number is.
func doneBy(p store.Person) entryOpt { return func(e *entryRow) { e.PersonID = &p.ID } }

// ticking makes an entry tick a step.
func ticking(s stepRow) entryOpt { return func(e *entryRow) { e.StepID = &s.ID } }

// voidedAt makes an entry one that was removed.
func voidedAt(e *entryRow) {
	at := time.Date(2027, time.January, 5, 12, 0, 0, 0, time.UTC)
	e.VoidedAt = &at
}

// logged writes an entry on a track: for the track's person, entered by
// them, unless the options say otherwise. An entry on a household goal is for
// nobody, whatever the options say it was done by: the fixture refuses to
// write one with a person, as the service will.
func logged(t *testing.T, db *store.DB, track trackRow, day dates.Date, value quantity.Quantity, opts ...entryOpt) entryRow {
	t.Helper()
	e := entryRow{
		GoalID: track.GoalID, TrackID: track.ID, OnDate: day, ValueMilli: value,
		PersonID: track.PersonID, RecordedByID: track.PersonID,
	}
	for _, o := range opts {
		o(&e)
	}
	g, err := getGoal(t.Context(), db, track.GoalID)
	if err != nil {
		t.Fatal(err)
	}
	if g.Audience == audienceHousehold && e.PersonID != nil {
		t.Fatal("logged: an entry on a household goal credits nobody; say who entered it with enteredBy")
	}
	made, err := insertEntry(t.Context(), db, e, db.Now())
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// withOrigin says how an entry came to be: "hand", "todo" or "reset".
func withOrigin(origin string) entryOpt { return func(e *entryRow) { e.Origin = origin } }
