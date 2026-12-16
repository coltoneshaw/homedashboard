package goals

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// names is the containers' names, in the order given.
func names(rows []containerRow) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Name
	}
	return out
}

func TestAFourLevelTreeReadsBackInOrder(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	stamped := dates.New(2026, 9, 1)

	// Written out of order: later siblings first, and one level stamped put
	// away with two levels under it.
	trips := aContainer(t, db, named("Trips"), sortedAt(2))
	year := aContainer(t, db, named("2027"), sortedAt(1))
	aContainer(t, db, named("Lake"), inside(trips))
	home := aContainer(t, db, named("At home"), inside(year), sortedAt(2))
	outside := aContainer(t, db, named("Getting outside"), inside(year), sortedAt(1), putAwayOn(stamped))
	kids := aContainer(t, db, named("With the kids"), inside(outside))
	deepest := aContainer(t, db, named("Bikes"), inside(kids))

	rows, err := listContainers(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	tree := newContainerTree(rows)

	want := []string{"2027", "Getting outside", "With the kids", "Bikes", "At home", "Trips", "Lake"}
	if got := names(tree.Ordered()); !slices.Equal(got, want) {
		t.Errorf("Ordered: %v, want %v", got, want)
	}
	if got := names(tree.Path(deepest.ID)); !slices.Equal(got, []string{"2027", "Getting outside", "With the kids", "Bikes"}) {
		t.Errorf("Path of the deepest: %v", got)
	}
	if deepest.Depth != 4 {
		t.Errorf("the deepest is at depth %d, want 4", deepest.Depth)
	}
	under := tree.Under(year.ID)
	slices.Sort(under)
	wantUnder := []int64{year.ID, home.ID, outside.ID, kids.ID, deepest.ID}
	slices.Sort(wantUnder)
	if !slices.Equal(under, wantUnder) {
		t.Errorf("Under the top: %v, want %v", under, wantUnder)
	}
	if got := tree.Under(999999); len(got) != 0 {
		t.Errorf("Under a container that does not exist: %v", got)
	}

	for _, tc := range []struct {
		c    containerRow
		on   dates.Date
		away bool
	}{
		{outside, stamped, true},
		{kids, stamped, true},
		{deepest, stamped, true},
		{home, dates.Date{}, false},
		{year, dates.Date{}, false},
	} {
		on, away := tree.PutAwayOn(tc.c.ID)
		if on != tc.on || away != tc.away {
			t.Errorf("PutAwayOn(%s): %s %v, want %s %v", tc.c.Name, on, away, tc.on, tc.away)
		}
	}
	if got, ok := tree.Get(kids.ID); !ok || got.Name != "With the kids" {
		t.Errorf("Get: %+v %v", got, ok)
	}
	if _, ok := tree.Get(999999); ok {
		t.Error("Get found a container that does not exist")
	}
}

func TestAThingChainIsNearestFirst(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	top := aContainer(t, db, named("2027"))
	middle := aContainer(t, db, named("Getting outside"), inside(top))
	low := aContainer(t, db, named("With the kids"), inside(middle))

	rows, err := listContainers(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	tree := newContainerTree(rows)

	want := []string{goalThing(7), containerThing(low.ID), containerThing(middle.ID), containerThing(top.ID), everythingThing}
	if got := tree.thingChain(7, low.ID); !slices.Equal(got, want) {
		t.Errorf("thingChain: %v, want %v", got, want)
	}
	if got := tree.containerChain(top.ID); !slices.Equal(got, []string{containerThing(top.ID), "goals.everything"}) {
		t.Errorf("containerChain of a top container: %v", got)
	}
	if goalThing(7) != "goals.goal.7" || containerThing(12) != "goals.container.12" {
		t.Errorf("thing ids: %q %q", goalThing(7), containerThing(12))
	}
}
