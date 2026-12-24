package goals_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// containers reads list-goal-containers and answers them by name.
func containers(t *testing.T, c *apitest.Client, query string) (map[string]wire.GoalContainer, []string, bool) {
	t.Helper()
	list := read[wire.GoalContainerList](t, c, "/api/v1/goal-containers"+query)
	byName := map[string]wire.GoalContainer{}
	names := make([]string, 0, len(list.Containers))
	for _, gc := range list.Containers {
		byName[gc.Name] = gc
		names = append(names, gc.Name)
	}
	return byName, names, list.IsMoreForParents
}

// pathNames is a container's path, by name.
func pathNames(gc wire.GoalContainer) []string {
	out := make([]string, 0, len(gc.Path))
	for _, r := range gc.Path {
		out = append(out, r.Name)
	}
	return out
}

// tracksCounted is every track a roll-up counted.
func tracksCounted(r wire.GoalRollup) int {
	c := r.Counts
	return c.OnTrack + c.Push + c.Behind + c.Over + c.None
}

// everyone shows a thing to the whole family by a rule of its own.
func (w *world) everyone(t *testing.T, thing string) {
	t.Helper()
	if err := w.db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: thing, Audience: store.AudienceEveryone}); err != nil {
		t.Fatal(err)
	}
}

func TestAnEmptyDatabaseAnswersAnEmptyList(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	for _, who := range []struct {
		name   string
		client *apitest.Client
	}{{"a parent", w.parent(t)}, {"the wall", w.wall(t)}} {
		resp := apitest.Do(t, who.client, http.MethodGet, "/api/v1/goal-containers", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		raw := apitest.Decode[json.RawMessage](t, resp)
		if got := string(raw); got != `{"containers":[],"isMoreForParents":false}` {
			t.Errorf("%s reads %s, want an empty list and the flag alone", who.name, got)
		}
	}
}

func TestTheTreeIsFlatAndInOrder(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	a := goals.AContainer(t, w.db, goals.Named("Outdoors"), goals.SortedAt(1))
	b := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(a))
	c := goals.AContainer(t, w.db, goals.Named("Long ones"), goals.Inside(b))
	goals.AContainer(t, w.db, goals.Named("Ridge loop"), goals.Inside(c))
	goals.AContainer(t, w.db, goals.Named("Indoors"), goals.SortedAt(2))

	byName, names, _ := containers(t, w.parent(t), "")
	if want := []string{"Outdoors", "Trails", "Long ones", "Ridge loop", "Indoors"}; !slices.Equal(names, want) {
		t.Fatalf("order %q, want %q", names, want)
	}
	for _, tc := range []struct {
		name  string
		depth int
		path  []string
	}{
		{"Outdoors", 1, []string{"Outdoors"}},
		{"Trails", 2, []string{"Outdoors", "Trails"}},
		{"Long ones", 3, []string{"Outdoors", "Trails", "Long ones"}},
		{"Ridge loop", 4, []string{"Outdoors", "Trails", "Long ones", "Ridge loop"}},
		{"Indoors", 1, []string{"Indoors"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := byName[tc.name]
			if got.Depth != tc.depth || !slices.Equal(pathNames(got), tc.path) {
				t.Errorf("depth %d path %q, want %d %q", got.Depth, pathNames(got), tc.depth, tc.path)
			}
		})
	}
}

func TestStateChoosesLiveOrPutAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	putAway := dates.New(2027, 2, 1)
	goals.AContainer(t, w.db, goals.Named("This year"), goals.SortedAt(1))
	last := goals.AContainer(t, w.db, goals.Named("Last year"), goals.SortedAt(2), goals.PutAwayOn(putAway))
	goals.AContainer(t, w.db, goals.Named("Last year's trips"), goals.Inside(last))
	parent := w.parent(t)

	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"", []string{"This year"}},
		{"?state=live", []string{"This year"}},
		{"?state=put_away", []string{"Last year", "Last year's trips"}},
		{"?state=all", []string{"This year", "Last year", "Last year's trips"}},
	} {
		t.Run(tc.query, func(t *testing.T) {
			byName, names, _ := containers(t, parent, tc.query)
			if !slices.Equal(names, tc.want) {
				t.Fatalf("%q, want %q", names, tc.want)
			}
			if gc, ok := byName["Last year"]; ok && (!gc.IsPutAway || gc.PutAwayOn == nil || *gc.PutAwayOn != putAway.String()) {
				t.Errorf("the stamped container reads put away %v on %v", gc.IsPutAway, gc.PutAwayOn)
			}
			if gc, ok := byName["Last year's trips"]; ok && (!gc.IsPutAway || gc.PutAwayOn != nil) {
				t.Errorf("the one inside it reads put away %v with its own stamp %v", gc.IsPutAway, gc.PutAwayOn)
			}
		})
	}
	refused(t, parent, "/api/v1/goal-containers?state=gone", http.StatusUnprocessableEntity)
}

func TestARollupCountsEveryDepth(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	mid := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(top))
	deep := goals.AContainer(t, w.db, goals.Named("Long ones"), goals.Inside(mid))
	goals.AHabit(t, w.db, goals.PlacedIn(deep), goals.ForEach(w.fi, w.wren)) // two tracks
	goals.ACount(t, w.db, goals.PlacedIn(mid))                               // one track
	goals.ACountdown(t, w.db, goals.PlacedIn(top))                           // none
	goals.AHabit(t, w.db, goals.PlacedIn(mid), goals.ClosedOn(dates.New(2027, 3, 1), "reached"))

	byName, _, _ := containers(t, w.parent(t), "")
	for _, tc := range []struct {
		name   string
		tracks int
		open   int
	}{
		{"Outdoors", 3, 3},
		{"Trails", 3, 2},
		{"Long ones", 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := byName[tc.name].Rollup
			if got := tracksCounted(r); got != tc.tracks {
				t.Errorf("counts %+v sum to %d tracks, want %d", r.Counts, got, tc.tracks)
			}
			if r.GoalsOpen != tc.open {
				t.Errorf("goalsOpen %d, want %d", r.GoalsOpen, tc.open)
			}
			if r.Worst == "" || r.Worst == "none" {
				t.Errorf("worst is %q, want the gravest status inside named", r.Worst)
			}
		})
	}
}

func TestARollupIsWordedByTheServer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	// A habit that has missed every week stands alone: it is to pick up. A
	// count by a date with nothing logged by March adds up: it is behind.
	alone := goals.AContainer(t, w.db, goals.Named("Habits"))
	goals.AHabit(t, w.db, goals.PlacedIn(alone))
	addsUp := goals.AContainer(t, w.db, goals.Named("Reading"))
	goals.ACount(t, w.db, goals.PlacedIn(addsUp), goals.Target(quantity.Whole(120)))
	byName, _, _ := containers(t, w.parent(t), "")

	for _, tc := range []struct {
		name  string
		label string
		tone  string
	}{
		{"Habits", "1 to pick up", "attention"},
		{"Reading", "1 behind", "alert"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := byName[tc.name].Rollup
			if r.Label != tc.label || r.Tone != tc.tone {
				t.Errorf("reads %q in %s, want %q in %s", r.Label, r.Tone, tc.label, tc.tone)
			}
			sum := 0
			for _, p := range r.Parts {
				sum += p.Count
			}
			if withStatus := tracksCounted(r) - r.Counts.None; sum != withStatus {
				t.Errorf("parts count %d tracks, %d have a status", sum, withStatus)
			}
			if strings.ContainsAny(r.Label, "%0123456789") && !strings.HasPrefix(r.Label, "1 ") {
				t.Errorf("the label %q holds a number that is not a count", r.Label)
			}
		})
	}
}

func TestARollupHoldsNoAmount(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Big ones"))
	inner := goals.AContainer(t, w.db, goals.Named("Bigger"), goals.Inside(top))
	big := goals.ACount(t, w.db, goals.PlacedIn(inner), goals.Target(quantity.Whole(7919)))
	goals.Logged(t, w.db, big.Tracks[0], dates.New(2027, 3, 1), quantity.Whole(6421))

	resp := apitest.Do(t, w.parent(t), http.MethodGet, "/api/v1/goal-containers", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var list struct {
		Containers []struct {
			Rollup json.RawMessage `json:"rollup"`
		} `json:"containers"`
	}
	if err := json.Unmarshal(apitest.Decode[json.RawMessage](t, resp), &list); err != nil {
		t.Fatal(err)
	}
	for _, c := range list.Containers {
		var keys func(any)
		keys = func(v any) {
			switch v := v.(type) {
			case map[string]any:
				for k, inner := range v {
					lower := strings.ToLower(k)
					if strings.HasSuffix(k, "Milli") || strings.Contains(lower, "percent") || strings.Contains(lower, "fraction") {
						t.Errorf("a roll-up holds %q: %s", k, c.Rollup)
					}
					keys(inner)
				}
			case []any:
				for _, inner := range v {
					keys(inner)
				}
			}
		}
		var tree any
		if err := json.Unmarshal(c.Rollup, &tree); err != nil {
			t.Fatal(err)
		}
		keys(tree)
		for _, amount := range []string{"7919", "6421", "7,919", "6,421"} {
			if strings.Contains(string(c.Rollup), amount) {
				t.Errorf("a roll-up holds the amount %s: %s", amount, c.Rollup)
			}
		}
	}
}

func TestARollupLeavesOutWhatIsHidden(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Family"))
	surprises := goals.AContainer(t, w.db, goals.Named("Plans"), goals.Inside(top))
	secret := goals.AHabit(t, w.db, goals.PlacedIn(surprises))
	goals.AHabit(t, w.db, goals.PlacedIn(top))
	w.forParents(t, goals.GoalThing(secret.Goal.SeriesID))

	for _, tc := range []struct {
		name      string
		client    *apitest.Client
		topTracks int
		inPlans   int
		more      bool
	}{
		{"the wall", w.wall(t), 1, 0, true},
		{"a parent", w.parent(t), 2, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			byName, _, more := containers(t, tc.client, "")
			if got := tracksCounted(byName["Family"].Rollup); got != tc.topTracks {
				t.Errorf("Family counts %d tracks, want %d", got, tc.topTracks)
			}
			plans := byName["Plans"].Rollup
			if got := tracksCounted(plans); got != tc.inPlans || (tc.inPlans == 0 && plans.Worst != "none") {
				t.Errorf("Plans counts %d tracks, worst %q; want %d", got, plans.Worst, tc.inPlans)
			}
			if more != tc.more {
				t.Errorf("isMoreForParents %v, want %v", more, tc.more)
			}
		})
	}
}

func TestAHiddenContainerIsNotInTheTree(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Family"))
	hidden := goals.AContainer(t, w.db, goals.Named("Birthday plans"), goals.Inside(top))
	shown := goals.AContainer(t, w.db, goals.Named("Cake"), goals.Inside(hidden))
	w.forParents(t, goals.ContainerThing(hidden.ID))
	w.everyone(t, goals.ContainerThing(shown.ID))

	resp := apitest.Do(t, w.wall(t), http.MethodGet, "/api/v1/goal-containers", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := apitest.Decode[json.RawMessage](t, resp)
	if strings.Contains(string(raw), "Birthday") {
		t.Errorf("the wall was sent the hidden container's name: %s", raw)
	}
	byName, names, more := containers(t, w.wall(t), "")
	if want := []string{"Family", "Cake"}; !slices.Equal(names, want) || !more {
		t.Fatalf("the wall reads %q (more %v), want %q and more", names, more, want)
	}
	cake := byName["Cake"]
	if cake.ParentID != nil || !slices.Equal(pathNames(cake), []string{"Cake"}) || cake.Depth != 1 {
		t.Errorf("Cake reads parent %v, path %q, depth %d; want a top container, depth 1, as the wall sees it",
			cake.ParentID, pathNames(cake), cake.Depth)
	}
	if got := read[wire.GoalContainerDetail](t, w.env.AsPerson(t, w.fi.ID), fmt.Sprintf("/api/v1/goal-containers/%d", shown.ID)); got.Depth != 1 {
		t.Errorf("a kid reads Cake at depth %d, want 1", got.Depth)
	}
	byName, _, _ = containers(t, w.parent(t), "")
	if got := byName["Cake"]; got.Depth != 3 || got.ParentID == nil {
		t.Errorf("a parent reads Cake at depth %d, parent %v; want 3 under Birthday plans", got.Depth, got.ParentID)
	}
}

// Whether there is more for the parents is the same whichever containers a
// reader asks for: a hidden container put away is not given away by it.
func TestContainersMoreForParentsDoesNotFollowState(t *testing.T) {
	t.Parallel()
	for _, hiddenAway := range []bool{false, true} {
		t.Run(fmt.Sprintf("hidden put away %v", hiddenAway), func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			goals.AContainer(t, w.db, goals.Named("Out loud"))
			goals.AContainer(t, w.db, goals.Named("Last year"), goals.PutAwayOn(dates.New(2027, 1, 1)))
			opts := []goals.ContainerOpt{goals.Named("In private")}
			if hiddenAway {
				opts = append(opts, goals.PutAwayOn(dates.New(2027, 1, 1)))
			}
			hidden := goals.AContainer(t, w.db, opts...)
			w.forParents(t, goals.ContainerThing(hidden.ID))
			for _, r := range []struct {
				name   string
				client *apitest.Client
				want   bool
			}{
				{"the bare wall", w.wall(t), true},
				{"Fi, a kid", w.env.AsPerson(t, w.fi.ID), true},
				{"a read token", w.env.AsService(t, "read"), true},
				{"a parent", w.parent(t), false},
			} {
				for _, q := range []string{"", "?state=live", "?state=put_away", "?state=all"} {
					if _, _, more := containers(t, r.client, q); more != r.want {
						t.Errorf("%s, list%s: more for parents %v, want %v", r.name, q, more, r.want)
					}
				}
			}
		})
	}
}

// TestAPutAwayContainerCountsOnlyWhatWasClosed puts a container away with a
// goal still open in it and two closed: the open one is put away and is in
// no count, the reached one counts on track and the missed one counts with
// no status, then and two months later.
func TestAPutAwayContainerCountsOnlyWhatWasClosed(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	putAway := dates.New(2027, 2, 28)
	last := goals.AContainer(t, w.db, goals.Named("Winter"), goals.PutAwayOn(putAway))
	habit := goals.AHabit(t, w.db, goals.PlacedIn(last))
	for day := goals.FixtureDay; day.Before(putAway); day = day.AddDays(1) {
		if day.Weekday() <= 3 { // Monday to Wednesday: three days a week
			goals.Logged(t, w.db, habit.Tracks[0], day, quantity.Whole(1))
		}
	}
	goals.ACount(t, w.db, goals.PlacedIn(last), goals.ClosedOn(dates.New(2027, 2, 1), "reached"))
	goals.ACount(t, w.db, goals.PlacedIn(last), goals.ClosedOn(dates.New(2027, 2, 1), "missed"))
	parent := w.parent(t)

	for _, later := range []time.Duration{0, 61 * 24 * time.Hour} {
		w.env.Clock.Advance(later)
		byName, _, _ := containers(t, parent, "?state=put_away")
		r := byName["Winter"].Rollup
		if want := (wire.GoalHealthCounts{OnTrack: 1, None: 1}); r.Counts != want || r.GoalsOpen != 0 || r.GoalsDone != 0 {
			t.Errorf("%v later the put-away container reads %+v, open %d, done %d; want %+v and none open",
				later, r.Counts, r.GoalsOpen, r.GoalsDone, want)
		}
	}
}

func TestContainerDetailHoldsWhatIsDirectlyInside(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	mid := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(top))
	deep := goals.AContainer(t, w.db, goals.Named("Long ones"), goals.Inside(mid))
	goals.AHabit(t, w.db, goals.PlacedIn(top), titled("Get outside"))
	goals.AHabit(t, w.db, goals.PlacedIn(deep), titled("Ridge loop"))
	hidden := goals.AContainer(t, w.db, goals.Named("Plans"))
	w.forParents(t, goals.ContainerThing(hidden.ID))

	got := read[wire.GoalContainerDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goal-containers/%d", top.ID))
	inside := make([]string, 0, len(got.Containers))
	held := make([]string, 0, len(got.Goals))
	for _, c := range got.Containers {
		inside = append(inside, c.Name)
	}
	for _, g := range got.Goals {
		held = append(held, g.Title)
	}
	if !slices.Equal(inside, []string{"Trails"}) || !slices.Equal(held, []string{"Get outside"}) {
		t.Errorf("Outdoors holds %q and %q, want only what is directly in it", inside, held)
	}
	if tracksCounted(got.Rollup) != 2 {
		t.Errorf("its own roll-up counts %d tracks, want both at any depth", tracksCounted(got.Rollup))
	}

	wall := w.wall(t)
	missing := refused(t, wall, "/api/v1/goal-containers/999999", http.StatusNotFound)
	if kept := refused(t, wall, fmt.Sprintf("/api/v1/goal-containers/%d", hidden.ID), http.StatusNotFound); kept != missing {
		t.Errorf("a hidden container reads %q, a missing one %q", kept, missing)
	}
}

func TestContainerEntries(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	mid := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(top))
	deep := goals.AContainer(t, w.db, goals.Named("Long ones"), goals.Inside(mid))
	ridge := goals.AHabit(t, w.db, goals.PlacedIn(deep), titled("Ridge loop"))
	walk := goals.AHabit(t, w.db, goals.PlacedIn(top), titled("Walk"))
	secret := goals.AHabit(t, w.db, goals.PlacedIn(mid), titled("A surprise"))
	elsewhere := goals.AHabit(t, w.db, titled("Elsewhere"))
	w.forParents(t, goals.GoalThing(secret.Goal.SeriesID))
	first := goals.Logged(t, w.db, walk.Tracks[0], dates.New(2027, 3, 2), quantity.Whole(1))
	second := goals.Logged(t, w.db, ridge.Tracks[0], dates.New(2027, 3, 3), quantity.Whole(1))
	goals.Logged(t, w.db, secret.Tracks[0], dates.New(2027, 3, 4), quantity.Whole(1))
	goals.Logged(t, w.db, elsewhere.Tracks[0], dates.New(2027, 3, 5), quantity.Whole(1))
	path := fmt.Sprintf("/api/v1/goal-containers/%d/entries?from=2027-03-01&to=2027-03-10", top.ID)

	for _, tc := range []struct {
		name   string
		client *apitest.Client
		want   []int64
		more   bool
	}{
		{"the wall", w.wall(t), []int64{second.ID, first.ID}, true},
		{"a parent", w.parent(t), nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := read[wire.GoalEntryList](t, tc.client, path)
			ids := make([]int64, 0, len(got.Entries))
			for _, e := range got.Entries {
				ids = append(ids, e.ID)
				if e.GoalID == nil || e.GoalTitle == "" {
					t.Errorf("entry %d does not name its goal", e.ID)
				}
			}
			if tc.want != nil && !slices.Equal(ids, tc.want) {
				t.Errorf("entries %v, want %v, newest first", ids, tc.want)
			}
			if tc.want == nil && len(ids) != 3 {
				t.Errorf("a parent reads %d entries, want the three under Outdoors", len(ids))
			}
			if got.IsMoreForParents != tc.more {
				t.Errorf("isMoreForParents %v, want %v", got.IsMoreForParents, tc.more)
			}
		})
	}
	refused(t, w.parent(t), fmt.Sprintf("/api/v1/goal-containers/%d/entries?from=2026-01-01&to=2027-03-10", top.ID),
		http.StatusUnprocessableEntity)
}
