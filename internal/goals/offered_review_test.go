package goals_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// liveFed is the goal's live entries that came from the module, by ref.
func liveFed(t *testing.T, g *garden, goalID int64) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	for _, e := range goals.AllEntries(t, g.db, goalID) {
		if e.VoidedAt == nil && e.SourceRef != "" {
			if _, twice := out[e.SourceRef]; twice {
				t.Errorf("ref %s is live twice", e.SourceRef)
			}
			out[e.SourceRef] = e.ValueMilli.Reveal()
		}
	}
	return out
}

// switchPlants switches the fake module on or off the way Admin does: the
// switch, then the platform's event.
func (g *garden) switchPlants(t *testing.T, on bool) {
	t.Helper()
	if err := g.db.ModuleSwitch(t.Context(), plantsID, on); err != nil {
		t.Fatal(err)
	}
	g.env.Bus.Publish(t.Context(), events.Event{Type: "module.updated", Topics: []string{"modules", "todos", "people"}})
}

func TestAFedEntryIsNotVoidedByHand(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(g *garden) *apitest.Client
	}{
		{"a parent", (*garden).asParent},
		{"Fi, a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.fi.ID) }},
		{"Wren, a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.wren.ID) }},
		{"a write token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "write") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march2, 3))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			fed := entriesOf(t, g.parent(t), made.ID)
			if len(fed) != 1 || fed[0].Origin != "source" {
				t.Fatalf("entries = %+v, want the one fed entry", fed)
			}
			if fed[0].CanVoid {
				t.Error("the fed entry says canVoid to a parent; the void route refuses it")
			}

			got := apitest.WantProblem(t, send(t, tc.client(g), http.MethodDelete, fmt.Sprintf("/api/v1/goal-entries/%d", fed[0].ID), nil), http.StatusConflict)
			if got != "Another screen keeps this entry." {
				t.Errorf("refused with %q", got)
			}
			if live := liveFed(t, g, made.ID); live["a"] != 3000 || len(live) != 1 {
				t.Errorf("fed entries after the refusal = %v", live)
			}
		})
	}
}

// Un-ticking a to-do voids only what a tick made, and a list's step route
// voids only a step: neither reaches a fed entry, which no to-do and no step
// ever made. A goal made from an offer is a total or a level, never a list.
func TestUnTickingCannotVoidAFedEntry(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	g.plants.set(liters, reading("a", march10, 1))
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	resp := send(t, g.parent(t), http.MethodDelete, fmt.Sprintf("/api/v1/todos/goal/%d/done?date=%s", made.Tracks[0].TrackID, march10), nil)
	if resp.StatusCode < 400 {
		t.Fatalf("un-ticking answered %d", resp.StatusCode)
	}
	if live := liveFed(t, g, made.ID); live["a"] != 1000 {
		t.Errorf("fed entries after un-ticking = %v", live)
	}
}

func TestAModuleSwitchedOffPausesItsGoals(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	g.plants.set(liters, reading("a", march1, 2))
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
	kid := g.env.AsPerson(t, g.fi.ID)

	g.switchPlants(t, false)
	g.plants.set(liters, reading("b", march2, 5))
	reads := g.plants.readCount()
	g.run(t)
	if g.plants.readCount() != reads {
		t.Error("the job read a module that is off")
	}
	if live := liveFed(t, g, made.ID); len(live) != 1 || live["a"] != 2000 {
		t.Errorf("fed entries while the module is off = %v, want them kept as they were", live)
	}
	src := read[wire.GoalDetail](t, g.parent(t), path).Source
	if src == nil || src.State != "paused" || src.Detail != "Its module is switched off. Nothing is read until it is on." || src.OpenURL != "" {
		t.Errorf("a parent's source while off = %+v", src)
	}
	if src := read[wire.GoalDetail](t, kid, path).Source; src == nil || src.State != "paused" || src.Detail != "" {
		t.Errorf("a kid's source while off = %+v", src)
	}

	g.switchPlants(t, true)
	g.run(t)
	if live := liveFed(t, g, made.ID); len(live) != 1 || live["b"] != 5000 {
		t.Errorf("fed entries after the module came back = %v, want the module's answer", live)
	}
	if src := read[wire.GoalDetail](t, g.parent(t), path).Source; src == nil || src.State != "ok" || src.Detail != "" {
		t.Errorf("a parent's source after the module came back = %+v", src)
	}
}

// Two passes of the job and two first reads at once: the source's row lock
// and the unique rule on (source, track, ref) leave one live entry per
// reading, and none of them fails.
func TestTwoPassesOfTheJobAtOnce(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	source, offer := goals.LiveSourceOf(t, g.db, made.ID), g.offer(t, liters)
	g.plants.set(liters, reading("a", march1, 2), reading("b", march2, 3))
	job := g.job(t)
	reads := g.plants.readCount()

	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Go(func() {
			<-start
			if i < 2 {
				if err := g.goals.Start(t.Context()); err != nil {
					errs[i] = err
					return
				}
				errs[i] = job.Run(t.Context())
				return
			}
			_, errs[i] = goals.ReadSource(t.Context(), g.goals, source, offer)
		})
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("pass %d failed: %v", i, err)
		}
	}
	if n := g.plants.readCount() - reads; n < 3 {
		t.Errorf("%d reads, want the two first reads and at least one pass", n)
	}
	if live := liveFed(t, g, made.ID); len(live) != 2 || live["a"] != 2000 || live["b"] != 3000 {
		t.Errorf("fed entries = %v, want one per reading", live)
	}
}

// A run an event marked reads the last five weeks; the hourly pass reads
// every day, so a change to an old reading is copied within the hour.
func TestAnEventReadsRecentDaysAndTheHourlyPassEveryDay(t *testing.T) {
	t.Parallel()
	may1 := dates.New(2027, 5, 1)
	g := newGarden(t, may1)
	box := goals.AContainer(t, g.db)
	g.plants.set(liters, reading("old", march2, 2), reading("new", may1, 1))
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	g.run(t) // the first run after a start is a full pass

	g.plants.set(liters, reading("old", march2, 7), reading("new", may1, 4))
	g.env.Bus.Publish(t.Context(), events.Event{Type: "plants.poured", Topics: []string{plantsID}})
	g.run(t)
	if live := liveFed(t, g, made.ID); live["old"] != 2000 || live["new"] != 4000 {
		t.Errorf("after a marked run = %v, want only the recent reading changed", live)
	}
	g.env.Clock.Advance(61 * time.Minute)
	g.run(t)
	if live := liveFed(t, g, made.ID); live["old"] != 7000 || live["new"] != 4000 {
		t.Errorf("after the hourly pass = %v, want both changed", live)
	}
}
