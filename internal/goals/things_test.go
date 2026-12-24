package goals_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestThingsListTheTree(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Outdoors"), goals.SortedAt(1))
	inner := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(top))
	away := goals.AContainer(t, w.db, goals.Named("Last year's"), goals.SortedAt(2), goals.PutAwayOn(dates.New(2027, 1, 1)))
	jan := dates.New(2027, 1, 1)
	first := goals.AHabit(t, w.db, goals.PlacedIn(inner), titled("Walk, autumn"),
		goals.StartingOn(dates.New(2026, 9, 7)), goals.ClosedOn(jan, "reached"))
	goals.AHabit(t, w.db, append(again(first, "repeat", jan), goals.PlacedIn(inner), titled("Walk, winter"))...)
	old := goals.AHabit(t, w.db, goals.PlacedIn(away), titled("Put by"), goals.With(archived))

	var mine []wire.VisibleThing
	for _, th := range read[wire.Visibility](t, w.parent(t), "/api/v1/visibility").Things {
		// Goals' pages are things too; the platform lists those.
		if th.Module == "goals" && !strings.HasPrefix(th.ID, "goals.page") {
			mine = append(mine, th)
		}
	}
	want := []wire.VisibleThing{
		{ID: goals.EverythingThing, Name: "Goals", Module: "goals", IsOpen: true},
		{ID: goals.ContainerThing(top.ID), Name: "Outdoors", Module: "goals", Parent: goals.EverythingThing, IsOpen: true},
		{ID: goals.ContainerThing(inner.ID), Name: "Trails", Module: "goals", Parent: goals.ContainerThing(top.ID), IsOpen: true},
		{ID: goals.GoalThing(first.Goal.SeriesID), Name: "Walk, winter", Module: "goals", Parent: goals.ContainerThing(inner.ID), IsOpen: true},
		{ID: goals.ContainerThing(away.ID), Name: "Last year's", Module: "goals", Parent: goals.EverythingThing, IsOpen: true},
		{ID: goals.GoalThing(old.Goal.SeriesID), Name: "Put by", Module: "goals", Parent: goals.ContainerThing(away.ID), IsOpen: true},
	}
	if len(mine) != len(want) {
		t.Fatalf("Goals lists %d things, want %d: %+v", len(mine), len(want), mine)
	}
	for i := range want {
		// What is listed is what the module says; who it is for is the
		// platform's, and the platform's tests hold it.
		mine[i].Effective = wire.VisibilityAudience{}
		if !reflect.DeepEqual(mine[i], want[i]) {
			t.Errorf("thing %d is %+v, want %+v", i, mine[i], want[i])
		}
	}
}
