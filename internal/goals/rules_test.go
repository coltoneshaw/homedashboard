package goals

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// rowCounts is how many containers and goals there are, for a test that
// proves a refusal wrote nothing.
func rowCounts(t *testing.T, db *store.DB) (containers, goals int) {
	t.Helper()
	cs, err := listContainers(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	gs, err := listGoalLinks(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	return len(cs), len(gs)
}

func TestCreateRulesRefuse(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	fam := aFamily(t, db)

	top := aContainer(t, db, named("2027"))
	second := aContainer(t, db, inside(top))
	third := aContainer(t, db, inside(second))
	fourth := aContainer(t, db, inside(third))
	missing := int64(999999)

	// A good goal of each kind, as createGoal is handed it, for the cases
	// below to break one way each.
	countFor := func(owners ...int64) newGoal {
		g := newGoal{Goal: goalRow{
			ContainerID: top.ID, Title: "Read books", TypeKey: "count", Shape: "total", Direction: "at_least",
			Counting: "sum", UnitKind: "count", UnitLabel: "books", StepMilli: quantity.Scale,
			Frame: "year", StartOn: fixtureDay, DueOn: fixtureDay.AddDays(361), Rhythm: "month",
			Audience: "people", Tracking: "each",
		}}
		for _, id := range owners {
			g.People = append(g.People, newGoalPerson{PersonID: id, Role: "owner"})
			g.Tracks = append(g.Tracks, newTrack{PersonID: &id, Target: whole(12)})
		}
		return g
	}
	shared := countFor(fam.finn.ID, fam.wren.ID)
	shared.Goal.Tracking, shared.Tracks = "shared", []newTrack{{Target: whole(12)}, {Target: whole(12)}}

	ownerWithNoTrack := countFor(fam.finn.ID, fam.wren.ID)
	ownerWithNoTrack.Tracks = ownerWithNoTrack.Tracks[:1]

	supporterTrack := countFor(fam.finn.ID)
	supporterTrack.People = append(supporterTrack.People, newGoalPerson{PersonID: fam.jo.ID, Role: "support"})
	supporterTrack.Tracks = append(supporterTrack.Tracks, newTrack{PersonID: &fam.jo.ID, Target: whole(12)})

	householdOwner := countFor(fam.alex.ID)
	householdOwner.Goal.Audience, householdOwner.Goal.Tracking = "household", "shared"
	householdOwner.Tracks = []newTrack{{Target: whole(12)}}

	stepsOnACount := countFor(fam.finn.ID)
	stepsOnACount.Steps = []newStep{{Title: "Chapter one"}}

	trackOnACountdown := newGoal{Goal: goalRow{
		ContainerID: top.ID, Title: "Lake trip", TypeKey: "countdown", Shape: "date", UnitKind: "none",
		StepMilli: quantity.Scale, Frame: "by_date", StartOn: fixtureDay, DueOn: fixtureDay.AddDays(180),
		Audience: "household", Tracking: "shared",
	}, Tracks: []newTrack{{}}}

	for _, tc := range []struct {
		name  string
		write func(ctx context.Context, tx store.Tx) error
	}{
		{"a fifth level", func(ctx context.Context, tx store.Tx) error {
			_, err := createContainer(ctx, tx, newContainer{ParentID: &fourth.ID, Name: "Fifth"}, db.Now())
			return err
		}},
		{"a child whose parent does not exist", func(ctx context.Context, tx store.Tx) error {
			_, err := createContainer(ctx, tx, newContainer{ParentID: &missing, Name: "Lost"}, db.Now())
			return err
		}},
		{"a shared goal with two tracks", goalMaker(db, shared)},
		{"an each goal with an owner who has no track", goalMaker(db, ownerWithNoTrack)},
		{"a track for a supporter", goalMaker(db, supporterTrack)},
		{"a household goal with an owner", goalMaker(db, householdOwner)},
		{"steps on a count", goalMaker(db, stepsOnACount)},
		{"a track on a countdown", goalMaker(db, trackOnACountdown)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			containers, goals := rowCounts(t, db)
			err := db.InTx(t.Context(), func(tx store.Tx) error { return tc.write(t.Context(), tx) })
			if tc.name == "a fifth level" { // a refusal of the house's state, not of the request
				if _, ok := errors.AsType[home.Refused](err); !ok || err.Error() == "" {
					t.Fatalf("want a 409 with a sentence, got %v", err)
				}
			} else if status, ok := errors.AsType[huma.StatusError](err); !ok || status.GetStatus() != http.StatusUnprocessableEntity || err.Error() == "" {
				t.Fatalf("want a 422 with a sentence, got %v", err)
			}
			if c, g := rowCounts(t, db); c != containers || g != goals {
				t.Errorf("a refusal wrote rows: %d containers and %d goals, were %d and %d", c, g, containers, goals)
			}
		})
	}

	// The same goals made right are taken, so each refusal above was for the
	// one thing it broke.
	deep := countFor(fam.finn.ID)
	deep.Goal.ContainerID = fourth.ID
	for name, good := range map[string]newGoal{
		"one each":                countFor(fam.finn.ID, fam.wren.ID),
		"a goal four levels down": deep,
		"a countdown alone":       {Goal: trackOnACountdown.Goal},
	} {
		makeGoal := goalMaker(db, good)
		if err := db.InTx(t.Context(), func(tx store.Tx) error { return makeGoal(t.Context(), tx) }); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
}

// goalMaker is a transaction that makes one goal.
func goalMaker(db *store.DB, in newGoal) func(ctx context.Context, tx store.Tx) error {
	return func(ctx context.Context, tx store.Tx) error {
		_, err := createGoal(ctx, tx, in, db.Now())
		return err
	}
}

func TestAHouseholdEntryCreditsNobody(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	fam := aFamily(t, db)

	dinner := aHabit(t, db, with(func(g *goalRow) { g.Title = "Dinner at the table" }))
	if dinner.Goal.Audience != "household" || dinner.Tracks[0].PersonID != nil {
		t.Fatalf("the fixture's default goal is the household's: %+v", dinner)
	}
	e := logged(t, db, dinner.Tracks[0], fixtureDay, quantity.Scale, enteredBy(fam.jo))
	if e.PersonID != nil {
		t.Errorf("a household entry is credited to person %d", *e.PersonID)
	}
	if e.RecordedByID == nil || *e.RecordedByID != fam.jo.ID {
		t.Errorf("a household entry keeps who entered it: %v", e.RecordedByID)
	}
}
