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
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// world is one test's server with the made-up family on it: Alex and Jo,
// the parents, Fi and Wren, the kids.
type world struct {
	env                *apitest.Env
	db                 *store.DB
	alex, jo, fi, wren store.Person
}

// newWorld starts a server whose household day is today.
func newWorld(t *testing.T, today dates.Date, opts ...apitest.Option) *world {
	t.Helper()
	env := moduletest.New(t, opts...)
	w := &world{env: env, db: env.DB}
	w.alex, w.jo, w.fi, w.wren = goals.TheFamily(t, env.DB)
	w.setToday(today)
	return w
}

// setToday moves the clock to the middle of a day in the household's zone.
func (w *world) setToday(day dates.Date) {
	w.env.Clock.Set(time.Date(day.Year, day.Month, day.Day, 18, 0, 0, 0, time.UTC))
}

// parent is Alex, signed in.
func (w *world) parent(t *testing.T) *apitest.Client { t.Helper(); return w.env.AsPerson(t, w.alex.ID) }

// wall is the wall with nobody signed in.
func (w *world) wall(t *testing.T) *apitest.Client { t.Helper(); return w.env.AsDevice(t) }

// forParents puts a thing under a "parents" rule.
func (w *world) forParents(t *testing.T, thing string) {
	t.Helper()
	if err := w.db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: thing, Audience: store.AudienceParents}); err != nil {
		t.Fatal(err)
	}
}

// read GETs a path and decodes the answer, failing on anything but 200.
func read[T any](t *testing.T, c *apitest.Client, path string) T {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, path, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[T](t, resp)
}

// refused GETs a path and answers the problem's detail, failing on any
// status but the one given.
func refused(t *testing.T, c *apitest.Client, path string, status int) string {
	t.Helper()
	return apitest.WantProblem(t, apitest.Do(t, c, http.MethodGet, path, nil), status)
}

// titles is the goals' titles, in the order answered.
func titles(list []wire.Goal) []string {
	out := make([]string, len(list))
	for i := range list {
		out[i] = list[i].Title
	}
	return out
}

// titled renames a goal.
func titled(title string) goals.GoalOpt {
	return goals.With(func(g *goals.GoalRow) { g.Title = title })
}

// archived archives a goal.
func archived(g *goals.GoalRow) {
	at := time.Date(2027, time.February, 1, 12, 0, 0, 0, time.UTC)
	g.ArchivedAt = &at
}

// march10 is the day most tests read on: a Wednesday in the fixtures' year.
var march10 = dates.New(2027, 3, 10)

func TestTheTypeCatalogueIsTheRegistry(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	reg, err := types.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	got := read[wire.GoalTypeList](t, w.wall(t), "/api/v1/goal-types").Types
	all := reg.All()
	if len(got) != len(all) {
		t.Fatalf("answered %d types, the registry has %d", len(got), len(all))
	}
	for i := range all {
		want, typ := &all[i], got[i]
		if typ.Key != want.Key || typ.Shape != string(want.Shape) || typ.Unit.Kind != string(want.Unit.Kind) {
			t.Errorf("type %d is %s (%s, %s), want %s (%s, %s)",
				i, typ.Key, typ.Shape, typ.Unit.Kind, want.Key, want.Shape, want.Unit.Kind)
		}
		if len(typ.Drawings) == 0 {
			t.Errorf("%s has no drawings", typ.Key)
		}
		if typ.CanCatchUp != want.CatchUp {
			t.Errorf("%s canCatchUp is %v, want %v", typ.Key, typ.CanCatchUp, want.CatchUp)
		}
	}
}

func TestListGoalsAnswersWhatIsLiveToday(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	home := goals.AContainer(t, w.db, goals.Named("At home"))
	away := goals.AContainer(t, w.db, goals.Named("Last year's"), goals.PutAwayOn(dates.New(2027, 3, 1)))

	goals.AHabit(t, w.db, goals.PlacedIn(home), titled("Live"))
	goals.AHabit(t, w.db, goals.PlacedIn(home), titled("Starts tomorrow"), goals.StartingOn(march10.AddDays(1)))
	goals.AHabit(t, w.db, goals.PlacedIn(home), titled("Closed"), goals.ClosedOn(dates.New(2027, 3, 1), "reached"))
	goals.AHabit(t, w.db, goals.PlacedIn(home), titled("Archived"), goals.With(archived))
	goals.AHabit(t, w.db, goals.PlacedIn(away), titled("Put away"))

	got := read[wire.GoalList](t, w.parent(t), "/api/v1/goals")
	if want := []string{"Live"}; !slices.Equal(titles(got.Goals), want) {
		t.Errorf("live today: %q, want %q", titles(got.Goals), want)
	}
}

func TestListGoalsByRange(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	c := goals.AContainer(t, w.db)
	goals.ACount(t, w.db, goals.PlacedIn(c), titled("Three years"),
		goals.With(func(g *goals.GoalRow) {
			g.Frame, g.StartOn, g.DueOn = "by_date", dates.New(2026, 1, 1), dates.New(2028, 12, 31)
		}))
	goals.ACount(t, w.db, goals.PlacedIn(c), titled("Closed in 2028"),
		goals.With(func(g *goals.GoalRow) {
			g.Frame, g.StartOn, g.DueOn = "by_date", dates.New(2026, 1, 1), dates.New(2028, 12, 31)
		}),
		goals.ClosedOn(dates.New(2028, 12, 31), "reached"))
	parent := w.parent(t)

	for _, year := range []int{2026, 2027, 2028} {
		path := fmt.Sprintf("/api/v1/goals?from=%d-03-01&to=%d-03-31", year, year)
		if got := titles(read[wire.GoalList](t, parent, path).Goals); !slices.Contains(got, "Three years") {
			t.Errorf("%d: %q does not hold the goal from 2026 to 2028", year, got)
		}
	}
	// A goal open past its end date is still live (02 section 5.1); one
	// closed on its end date is not.
	got := titles(read[wire.GoalList](t, parent, "/api/v1/goals?from=2029-03-01&to=2029-03-31").Goals)
	if want := []string{"Three years"}; !slices.Equal(got, want) {
		t.Errorf("2029: %q, want only the goal still open: %q", got, want)
	}

	for path, why := range map[string]string{
		"/api/v1/goals?from=2027-01-01&to=2028-02-06": "a range of more than 400 days",
		"/api/v1/goals?from=2027-03-10&to=2027-03-01": "a to before from",
		"/api/v1/goals?from=2027-03-01":               "from alone",
		"/api/v1/goals?to=2027-03-01":                 "to alone",
	} {
		if detail := refused(t, parent, path, http.StatusUnprocessableEntity); detail == "" {
			t.Errorf("%s was refused with no sentence", why)
		}
	}
}

func TestListGoalsNarrows(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	mid := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(top))
	deep := goals.AContainer(t, w.db, goals.Named("Long ones"), goals.Inside(mid))
	other := goals.AContainer(t, w.db, goals.Named("Indoors"))

	goals.AHabit(t, w.db, goals.PlacedIn(deep), titled("Deep down"), goals.ForEach(w.fi), goals.SupportedBy(w.wren))
	goals.AHabit(t, w.db, goals.PlacedIn(other), titled("Elsewhere"), goals.ForEach(w.wren))
	done := goals.ACount(t, w.db, goals.PlacedIn(other), titled("Done already"), goals.Target(quantity.Whole(1)))
	goals.Logged(t, w.db, done.Tracks[0], dates.New(2027, 2, 1), quantity.Whole(1))
	goals.AHabit(t, w.db, goals.PlacedIn(other), titled("Closed"), goals.ClosedOn(dates.New(2027, 3, 1), "reached"))
	goals.AHabit(t, w.db, goals.PlacedIn(other), titled("Archived"), goals.With(archived))
	parent := w.parent(t)

	for _, tc := range []struct {
		path string
		want []string
	}{
		{fmt.Sprintf("/api/v1/goals?containerId=%d", top.ID), []string{"Deep down"}},
		{fmt.Sprintf("/api/v1/goals?personId=%d", w.fi.ID), []string{"Deep down"}},
		// Wren supports "Deep down" and owns "Elsewhere": only what she owns.
		{fmt.Sprintf("/api/v1/goals?personId=%d", w.wren.ID), []string{"Elsewhere"}},
		{"/api/v1/goals?state=active", []string{"Deep down", "Elsewhere"}},
		{"/api/v1/goals?state=done", []string{"Done already"}},
		{"/api/v1/goals?state=closed", []string{"Closed"}},
		{"/api/v1/goals?state=archived", []string{"Archived"}},
	} {
		got := titles(read[wire.GoalList](t, parent, tc.path).Goals)
		slices.Sort(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.path, got, tc.want)
		}
	}
	refused(t, parent, "/api/v1/goals?state=paused", http.StatusUnprocessableEntity)
}

func TestGetGoalIs404WhenHidden(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	hidden := goals.AHabit(t, w.db)
	w.forParents(t, goals.GoalThing(hidden.Goal.ID))
	wall, parent := w.wall(t), w.parent(t)

	for _, path := range []string{"/api/v1/goals/%d", "/api/v1/goals/%d/entries"} {
		missing := refused(t, wall, fmt.Sprintf(path, 999999), http.StatusNotFound)
		kept := refused(t, wall, fmt.Sprintf(path, hidden.Goal.ID), http.StatusNotFound)
		if missing != kept {
			t.Errorf("%s: a hidden goal reads %q, a missing one %q; they must be the same", path, kept, missing)
		}
		resp := apitest.Do(t, parent, http.MethodGet, fmt.Sprintf(path, hidden.Goal.ID), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
	}
}

func TestTheHintIsOneBit(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	open := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	other := goals.AContainer(t, w.db, goals.Named("Indoors"))
	goals.AHabit(t, w.db, goals.PlacedIn(open), titled("Get outside"))
	secret := goals.AHabit(t, w.db, goals.PlacedIn(other), titled("A surprise for the kids"))
	w.forParents(t, goals.GoalThing(secret.Goal.ID))

	resp := apitest.Do(t, w.wall(t), http.MethodGet, "/api/v1/goals", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := apitest.Decode[json.RawMessage](t, resp)
	var list wire.GoalList
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	if !list.IsMoreForParents {
		t.Error("the wall was not told there is more for the parents")
	}
	if strings.Contains(string(raw), "surprise") || len(list.Goals) != 1 {
		t.Errorf("the wall was sent something of the hidden goal: %s", raw)
	}
	if list.Rollup.GoalsOpen != 1 {
		t.Errorf("the roll-up counts %d open goals for the wall, want the one it sees", list.Rollup.GoalsOpen)
	}

	if read[wire.GoalList](t, w.parent(t), "/api/v1/goals").IsMoreForParents {
		t.Error("a parent was told there is more for the parents")
	}
	path := fmt.Sprintf("/api/v1/goals?containerId=%d", open.ID)
	if !read[wire.GoalList](t, w.wall(t), path).IsMoreForParents {
		t.Error("asked only about a container the hidden goal is not in, the wall was not told there is more: the hint follows the reader's filters")
	}
}

func TestAGoalInAHiddenContainerHasNoPath(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	top := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	private := goals.AContainer(t, w.db, goals.Named("Birthday plans"), goals.Inside(top))
	inner := goals.AContainer(t, w.db, goals.Named("Trails"), goals.Inside(private))
	shown := goals.AHabit(t, w.db, goals.PlacedIn(private), titled("Get outside"))
	deeper := goals.AHabit(t, w.db, goals.PlacedIn(inner), titled("Walk the long loop"))
	w.forParents(t, goals.ContainerThing(private.ID))
	// The two goals, and the container below the hidden one, are shown to
	// everyone by rules of their own.
	for _, thing := range []string{goals.GoalThing(shown.Goal.ID), goals.GoalThing(deeper.Goal.ID), goals.ContainerThing(inner.ID)} {
		if err := w.db.VisibilityPut(t.Context(), store.VisibilityRule{Thing: thing, Audience: store.AudienceEveryone}); err != nil {
			t.Fatal(err)
		}
	}

	resp := apitest.Do(t, w.wall(t), http.MethodGet, "/api/v1/goals", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	raw := apitest.Decode[json.RawMessage](t, resp)
	if strings.Contains(string(raw), "Birthday") {
		t.Errorf("the wall was sent the hidden container's name: %s", raw)
	}
	var list wire.GoalList
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	paths := map[string][]string{}
	for _, g := range list.Goals {
		names := make([]string, 0, len(g.ContainerPath))
		for _, c := range g.ContainerPath {
			names = append(names, c.Name)
		}
		paths[g.Title] = names
	}
	if got := paths["Get outside"]; len(got) != 0 {
		t.Errorf("a goal whose own container is hidden has the path %q, want none", got)
	}
	for _, g := range list.Goals {
		if g.Title == "Get outside" && g.ContainerID != 0 {
			t.Errorf("a goal whose own container is hidden names it: containerId %d", g.ContainerID)
		}
	}
	if got := read[wire.Goal](t, w.env.AsPerson(t, w.fi.ID), fmt.Sprintf("/api/v1/goals/%d", shown.Goal.ID)); got.ContainerID != 0 {
		t.Errorf("a kid is told the hidden container's id %d", got.ContainerID)
	}
	if got := read[wire.Goal](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", shown.Goal.ID)); got.ContainerID != private.ID {
		t.Errorf("a parent reads containerId %d, want %d", got.ContainerID, private.ID)
	}
	if got, want := paths["Walk the long loop"], []string{"Trails"}; !slices.Equal(got, want) {
		t.Errorf("a goal below a hidden container has the path %q, want only what is below it: %q", got, want)
	}

	full := read[wire.Goal](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", deeper.Goal.ID))
	if len(full.ContainerPath) != 3 {
		t.Errorf("a parent reads the path %+v, want all three containers", full.ContainerPath)
	}
}

func TestEntriesInARange(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	each := goals.AHabit(t, w.db, goals.ForEach(w.alex, w.fi))
	alexs, fis := each.Tracks[0], each.Tracks[1]
	byJo := goals.Logged(t, w.db, alexs, dates.New(2027, 3, 1), quantity.Whole(1), goals.EnteredBy(w.jo))
	own := goals.Logged(t, w.db, alexs, dates.New(2027, 3, 2), quantity.Whole(1))
	forFi := goals.Logged(t, w.db, fis, dates.New(2027, 3, 3), quantity.Whole(1), goals.EnteredBy(w.alex))
	voided := goals.Logged(t, w.db, fis, dates.New(2027, 3, 4), quantity.Whole(1), goals.VoidedAt)
	goals.Logged(t, w.db, fis, dates.New(2027, 2, 1), quantity.Whole(1)) // before the range
	household := goals.AHabit(t, w.db)
	shared := goals.Logged(t, w.db, household.Tracks[0], dates.New(2027, 3, 5), quantity.Whole(1), goals.EnteredBy(w.jo))
	parent := w.parent(t)

	path := fmt.Sprintf("/api/v1/goals/%d/entries?from=2027-03-01&to=2027-03-10", each.Goal.ID)
	got := read[wire.GoalEntryList](t, parent, path)
	ids := make([]int64, 0, len(got.Entries))
	for _, e := range got.Entries {
		ids = append(ids, e.ID)
	}
	if want := []int64{voided.ID, forFi.ID, own.ID, byJo.ID}; !slices.Equal(ids, want) {
		t.Fatalf("entries %v, want %v, newest first", ids, want)
	}
	if !got.Entries[0].IsVoided || got.Entries[1].IsVoided {
		t.Error("the removed entry is not marked, or another is")
	}
	enteredBy := map[int64]*int64{}
	for _, e := range got.Entries {
		enteredBy[e.ID] = e.EnteredByID
	}
	if e := enteredBy[byJo.ID]; e == nil || *e != w.jo.ID {
		t.Errorf("Alex's entry typed by Jo says it was entered by %v, want Jo", e)
	}
	if enteredBy[own.ID] != nil || enteredBy[forFi.ID] != nil {
		t.Error("who entered it is sent for an entry that is not one parent's entered by the other")
	}
	if got.IsMoreForParents {
		t.Error("one goal's entries said there is more for the parents")
	}

	narrowed := read[wire.GoalEntryList](t, parent, fmt.Sprintf("%s&trackId=%d", path, alexs.ID))
	if len(narrowed.Entries) != 2 {
		t.Errorf("trackId gave %d entries, want Alex's two", len(narrowed.Entries))
	}

	hh := read[wire.GoalEntryList](t, parent,
		fmt.Sprintf("/api/v1/goals/%d/entries?from=2027-03-01&to=2027-03-10", household.Goal.ID))
	if len(hh.Entries) != 1 || hh.Entries[0].ID != shared.ID || hh.Entries[0].PersonID != nil {
		t.Errorf("the household's entry is %+v, want it with no person", hh.Entries)
	}

	refused(t, parent, fmt.Sprintf("/api/v1/goals/%d/entries?from=2026-01-01&to=2027-03-10", each.Goal.ID),
		http.StatusUnprocessableEntity)
}

func TestEntriesAcrossEveryGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	outdoors := goals.AContainer(t, w.db, goals.Named("Outdoors"))
	indoors := goals.AContainer(t, w.db, goals.Named("Indoors"))
	walk := goals.AHabit(t, w.db, goals.PlacedIn(outdoors), titled("Walk"), goals.ForEach(w.fi))
	read5 := goals.ACount(t, w.db, goals.PlacedIn(indoors), titled("Read"), goals.ForEach(w.wren))
	secret := goals.AHabit(t, w.db, goals.PlacedIn(indoors), titled("A surprise"), goals.ForEach(w.wren))
	w.forParents(t, goals.GoalThing(secret.Goal.ID))
	first := goals.Logged(t, w.db, walk.Tracks[0], dates.New(2027, 3, 2), quantity.Whole(1))
	second := goals.Logged(t, w.db, read5.Tracks[0], dates.New(2027, 3, 3), quantity.Whole(1))
	goals.Logged(t, w.db, secret.Tracks[0], dates.New(2027, 3, 4), quantity.Whole(1))

	const path = "/api/v1/goal-entries?from=2027-03-01&to=2027-03-10"
	got := read[wire.GoalEntryList](t, w.wall(t), path)
	if len(got.Entries) != 2 || got.Entries[0].ID != second.ID || got.Entries[1].ID != first.ID {
		t.Fatalf("the wall reads %+v, want the two it may see, newest first", got.Entries)
	}
	if g := got.Entries[0]; g.GoalID == nil || *g.GoalID != read5.Goal.ID || g.GoalTitle != "Read" {
		t.Errorf("an entry across every goal names its goal as %v %q", g.GoalID, g.GoalTitle)
	}
	if !got.IsMoreForParents {
		t.Error("the wall was not told there is more for the parents")
	}

	all := read[wire.GoalEntryList](t, w.parent(t), path)
	if len(all.Entries) != 3 || all.IsMoreForParents {
		t.Errorf("a parent reads %d entries and the hint %v, want 3 and false", len(all.Entries), all.IsMoreForParents)
	}
	fis := read[wire.GoalEntryList](t, w.parent(t), fmt.Sprintf("%s&personId=%d", path, w.fi.ID))
	if len(fis.Entries) != 1 || fis.Entries[0].ID != first.ID {
		t.Errorf("personId gave %+v, want Fi's one entry", fis.Entries)
	}
	refused(t, w.parent(t), "/api/v1/goal-entries?from=2026-01-01&to=2027-03-10", http.StatusUnprocessableEntity)
}

// again makes a goal that does another again, or replaces it, from a day.
func again(prev goals.MadeGoal, kind string, from dates.Date) []goals.GoalOpt {
	return []goals.GoalOpt{
		goals.With(func(g *goals.GoalRow) { g.ContinuesGoalID, g.ContinuesKind = &prev.Goal.ID, kind }),
		goals.StartingOn(from),
	}
}

func TestAGoalIsReadByItsSeries(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	c := goals.AContainer(t, w.db)
	jan := dates.New(2027, 1, 1)
	first := goals.AHabit(t, w.db, goals.PlacedIn(c), titled("Get outside, autumn"),
		goals.StartingOn(dates.New(2026, 9, 7)), goals.ClosedOn(jan, "reached"))
	newer := goals.AHabit(t, w.db, append(again(first, "repeat", jan), goals.PlacedIn(c), titled("Get outside, winter"))...)
	parent := w.parent(t)

	got := read[wire.GoalDetail](t, parent, fmt.Sprintf("/api/v1/goal-series/%d", first.Goal.ID))
	if got.ID != newer.Goal.ID || got.SeriesID != first.Goal.ID {
		t.Errorf("the series answers goal %d of series %d, want %d of %d", got.ID, got.SeriesID, newer.Goal.ID, first.Goal.ID)
	}
	if got.Before == nil || got.Before.ID != first.Goal.ID {
		t.Errorf("before is %+v, want the goal it does again", got.Before)
	}
	old := read[wire.GoalDetail](t, parent, fmt.Sprintf("/api/v1/goals/%d", first.Goal.ID))
	if old.After == nil || old.After.ID != newer.Goal.ID {
		t.Errorf("after is %+v, want the goal that does it again", old.After)
	}

	// An archived newest goal is still what the series answers.
	lone := goals.AHabit(t, w.db, goals.PlacedIn(c), titled("Put by"), goals.With(archived))
	if got := read[wire.GoalDetail](t, parent, fmt.Sprintf("/api/v1/goal-series/%d", lone.Goal.ID)); got.ID != lone.Goal.ID {
		t.Errorf("an archived goal's series answers %d", got.ID)
	}

	// A hidden series reads as a missing one.
	w.forParents(t, goals.GoalThing(first.Goal.ID))
	wall := w.wall(t)
	missing := refused(t, wall, "/api/v1/goal-series/999999", http.StatusNotFound)
	if kept := refused(t, wall, fmt.Sprintf("/api/v1/goal-series/%d", first.Goal.ID), http.StatusNotFound); kept != missing {
		t.Errorf("a hidden series reads %q, a missing one %q", kept, missing)
	}
}

func TestOneGoalCarriesAYearOfMarks(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2025, 12, 29)))
	for day := dates.New(2025, 12, 29); day.Before(march10); day = day.AddDays(3) {
		goals.Logged(t, w.db, habit.Tracks[0], day, quantity.Whole(1))
	}
	parent := w.parent(t)

	marks := func(tr wire.GoalTrack) []wire.GoalMark {
		if tr.Record == nil {
			t.Fatal("the track has no record")
		}
		return tr.Record.Marks
	}
	list := read[wire.GoalList](t, parent, "/api/v1/goals").Goals
	if len(list) != 1 {
		t.Fatalf("listed %d goals", len(list))
	}
	short := marks(list[0].Tracks[0])
	one := marks(read[wire.Goal](t, parent, fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)).Tracks[0])
	bySeries := marks(read[wire.Goal](t, parent, fmt.Sprintf("/api/v1/goal-series/%d", habit.Goal.ID)).Tracks[0])
	if len(short) != 12 || len(one) != 53 || len(bySeries) != 53 {
		t.Fatalf("marks: %d on the list, %d on the goal, %d by series; want 12, 53, 53", len(short), len(one), len(bySeries))
	}
	if !slices.Equal(short, one[41:]) {
		t.Errorf("the list's twelve are not the last twelve of the 53:\n%v\n%v", short, one[41:])
	}
}

func TestSeriesReachesAsFarAsItsSpan(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	daily := goals.With(func(g *goals.GoalRow) { g.Period, g.Rhythm = "day", "day" })
	start := dates.New(2025, 3, 3)
	// A series has a point for each day with an entry (07 section 10.3), so
	// each goal here is kept every day.
	everyDay := func(g goals.MadeGoal, from, to dates.Date) {
		t.Helper()
		for day := from; !day.After(to); day = day.AddDays(1) {
			goals.Logged(t, w.db, g.Tracks[0], day, quantity.Whole(1))
		}
	}
	old := goals.AHabit(t, w.db, daily, goals.StartingOn(start), goals.Target(quantity.Whole(1)))
	everyDay(old, start, march10)
	parent := w.parent(t)
	points := func(path string) []wire.GoalPoint {
		t.Helper()
		return read[wire.Goal](t, parent, path).Tracks[0].Series
	}
	path := fmt.Sprintf("/api/v1/goal-series/%d", old.Goal.ID)

	if got := points(path); len(got) == 0 || len(got) > 1 {
		t.Errorf("a daily goal's running period has %d points, want one day's", len(got))
	}
	if got := points(path + "?span=year"); len(got) != 366 {
		t.Errorf("span=year gave %d points, want 366", len(got))
	}
	all := points(path + "?span=all")
	if len(all) == 0 || len(all) > 400 || all[0].On != start.String() {
		t.Errorf("span=all gave %d points from %v, want at most 400 from %s", len(all), firstOn(all), start)
	}
	refused(t, parent, path+"?span=ever", http.StatusUnprocessableEntity)

	// A goal done again reaches back through what it repeats, and never
	// through what it replaced.
	jan := dates.New(2027, 1, 1)
	c := goals.AContainer(t, w.db)
	earlier := goals.AHabit(t, w.db, daily, goals.PlacedIn(c), goals.StartingOn(dates.New(2026, 10, 5)),
		goals.ClosedOn(jan, "reached"))
	repeat := goals.AHabit(t, w.db, append(again(earlier, "repeat", jan), daily, goals.PlacedIn(c))...)
	replaced := goals.AHabit(t, w.db, daily, goals.PlacedIn(c), goals.StartingOn(dates.New(2026, 10, 5)),
		goals.ClosedOn(jan, "replaced"))
	replacement := goals.AHabit(t, w.db, append(again(replaced, "replacement", jan), daily, goals.PlacedIn(c))...)
	for _, g := range []goals.MadeGoal{earlier, replaced} {
		everyDay(g, dates.New(2026, 10, 5), jan.AddDays(-1))
	}
	for _, g := range []goals.MadeGoal{repeat, replacement} {
		everyDay(g, jan, march10)
	}

	for _, span := range []string{"", "?span=period", "?span=year"} {
		if got := firstOn(points(fmt.Sprintf("/api/v1/goal-series/%d%s", earlier.Goal.ID, span))); got < jan.String() {
			t.Errorf("a repeat's %q reaches back to %s, before its own start", span, got)
		}
	}
	if got := firstOn(points(fmt.Sprintf("/api/v1/goal-series/%d?span=all", earlier.Goal.ID))); got != "2026-10-05" {
		t.Errorf("a repeat's span=all starts on %s, want the start of the goal it repeats", got)
	}
	if got := firstOn(points(fmt.Sprintf("/api/v1/goal-series/%d?span=all", replaced.Goal.ID))); got < jan.String() {
		t.Errorf("a replacement's span=all reaches back to %s, into the goal it replaced", got)
	}
}

// firstOn is the day of a series' first point, or "" for none.
func firstOn(points []wire.GoalPoint) string {
	if len(points) == 0 {
		return ""
	}
	return points[0].On
}

func TestOverIsWorded(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	// A cap: no built-in type offers one, and the schema allows it.
	cap5 := goals.ACount(t, w.db, goals.Target(quantity.Whole(5)),
		goals.With(func(g *goals.GoalRow) { g.Direction = "at_most" }))
	for _, day := range []dates.Date{dates.New(2027, 1, 10), dates.New(2027, 2, 10), dates.New(2027, 3, 1)} {
		goals.Logged(t, w.db, cap5.Tracks[0], day, quantity.Whole(3))
	}
	tr := read[wire.Goal](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", cap5.Goal.ID)).Tracks[0]
	if tr.Health != "over" || !strings.HasPrefix(tr.HealthLabel, "Over") || tr.Tone != "attention" {
		t.Errorf("a cap gone over reads %s %q in %s, want over, a chip starting Over, attention", tr.Health, tr.HealthLabel, tr.Tone)
	}
}

func TestAHiddenSentenceHoldsNoAmount(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	const target, done = 7919, 6421
	sum := goals.With(func(g *goals.GoalRow) { g.Counting = "sum" })
	made := []goals.MadeGoal{
		goals.ACount(t, w.db, goals.Target(quantity.Whole(target))),
		goals.AHabit(t, w.db, sum, goals.Target(quantity.Whole(target))),
		goals.AMeasure(t, w.db, goals.StartsAt(quantity.Whole(target)), goals.Target(quantity.Whole(target-1000))),
	}
	for _, g := range made {
		goals.Logged(t, w.db, g.Tracks[0], dates.New(2027, 3, 8), quantity.Whole(done))
	}
	forms := func(n int) []string {
		s := fmt.Sprint(n)
		return []string{s, s[:1] + "," + s[1:], s + ".0"}
	}
	for _, g := range made {
		tr := read[wire.Goal](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID)).Tracks[0]
		sentences := map[string]string{"standingInWords": tr.StandingInWords}
		if tr.Running != nil {
			sentences["running.labelInWords"] = tr.Running.LabelInWords
		}
		if tr.Ask != nil {
			sentences["ask.textInWords"] = tr.Ask.TextInWords
		}
		if tr.Pace != nil {
			sentences["pace.textInWords"] = tr.Pace.TextInWords
		}
		for field, text := range sentences {
			for _, n := range []int{target, done, target - 1000, target - done} {
				for _, form := range forms(n) {
					if strings.Contains(text, form) {
						t.Errorf("%s: %s %q holds the amount %s", g.Goal.TypeKey, field, text, form)
					}
				}
			}
		}
	}
}

func TestATrackCarriesItsFacts(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	logged := dates.New(2027, 3, 8)
	count := goals.ACount(t, w.db)
	goals.Logged(t, w.db, count.Tracks[0], logged, quantity.Whole(2))
	habit := goals.AHabit(t, w.db)
	goals.Logged(t, w.db, habit.Tracks[0], logged, quantity.Whole(1))
	measure := goals.AMeasure(t, w.db)
	goals.Logged(t, w.db, measure.Tracks[0], logged, quantity.Whole(78))
	checklist := goals.AChecklist(t, w.db)
	countdown := goals.ACountdown(t, w.db)

	byID := map[int64]wire.Goal{}
	for _, g := range read[wire.GoalList](t, w.parent(t), "/api/v1/goals").Goals {
		byID[g.ID] = g
	}
	track := func(g goals.MadeGoal) wire.GoalTrack {
		t.Helper()
		got, ok := byID[g.Goal.ID]
		if !ok || len(got.Tracks) != 1 {
			t.Fatalf("%s: listed %v with %d tracks", g.Goal.TypeKey, ok, len(got.Tracks))
		}
		return got.Tracks[0]
	}
	has := func(typ, fact string, present, want bool) {
		t.Helper()
		if present != want {
			t.Errorf("%s: %s present is %v, want %v", typ, fact, present, want)
		}
	}

	// Every track has a status, worded, and where it stands.
	for _, g := range []goals.MadeGoal{count, habit, measure, checklist} {
		tr := track(g)
		if tr.Health == "" || tr.Tone == "" || tr.Standing == "" || tr.StandingInWords == "" {
			t.Errorf("%s: health %q tone %q standing %q / %q", g.Goal.TypeKey, tr.Health, tr.Tone, tr.Standing, tr.StandingInWords)
		}
		if tr.Health != "none" && tr.HealthLabel == "" {
			t.Errorf("%s: %s has no chip", g.Goal.TypeKey, tr.Health)
		}
	}

	// A count by a date adds up: a pace and a due line, no streak.
	c := track(count)
	has("count", "fraction", c.Fraction != nil, true)
	has("count", "dueFraction", c.DueFraction != nil, true)
	has("count", "pace", c.Pace != nil, true)
	has("count", "running", c.Running != nil, true)
	has("count", "streak", c.Streak != nil, false)
	has("count", "lastOn", c.LastOn != nil && *c.LastOn == logged.String(), true)

	// A habit stands alone: a streak and a record, no pace.
	h := track(habit)
	has("habit", "streak", h.Streak != nil, true)
	has("habit", "record", h.Record != nil && len(h.Record.Marks) > 0, true)
	has("habit", "running", h.Running != nil, true)
	has("habit", "ask", h.Ask != nil, true)
	has("habit", "pace", h.Pace != nil, false)
	has("habit", "dueFraction", h.DueFraction != nil, false)

	// A measure is a level by a date: how far it has moved, and its pace.
	m := track(measure)
	has("measure", "fraction", m.Fraction != nil, true)
	has("measure", "dueFraction", m.DueFraction != nil, true)
	has("measure", "streak", m.Streak != nil, false)
	has("measure", "amounts", m.Amounts != nil && m.Amounts.StartMilli != nil, true)

	// A checklist asks for its next step.
	l := track(checklist)
	has("checklist", "a step to tick", l.Ask != nil && l.Ask.StepID != nil && l.Ask.IsTickable, true)
	has("checklist", "streak", l.Streak != nil, false)

	// A countdown has no track, only its days.
	d := byID[countdown.Goal.ID]
	if len(d.Tracks) != 0 || d.DaysLeft == nil || *d.DaysLeft != 124 {
		t.Errorf("countdown: %d tracks, days left %v; want none and 124", len(d.Tracks), d.DaysLeft)
	}
}

func TestAnEarlierRepeatTheReaderCannotSeeIsLeftOut(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	daily := goals.With(func(g *goals.GoalRow) { g.Period, g.Rhythm = "day", "day" })
	jan := dates.New(2027, 1, 1)
	shown, kept := goals.AContainer(t, w.db), goals.AContainer(t, w.db)
	earlier := goals.AHabit(t, w.db, daily, goals.PlacedIn(kept), goals.StartingOn(dates.New(2026, 10, 5)),
		goals.ClosedOn(jan, "reached"), goals.Target(quantity.Whole(1)))
	repeat := goals.AHabit(t, w.db, append(again(earlier, "repeat", jan), daily, goals.PlacedIn(shown), goals.Target(quantity.Whole(1)))...)
	for day := dates.New(2026, 10, 5); day.Before(jan); day = day.AddDays(1) {
		goals.Logged(t, w.db, earlier.Tracks[0], day, quantity.Whole(1))
	}
	for day := jan; !day.After(march10); day = day.AddDays(1) {
		goals.Logged(t, w.db, repeat.Tracks[0], day, quantity.Whole(1))
	}
	w.forParents(t, goals.ContainerThing(kept.ID))

	series := fmt.Sprintf("/api/v1/goal-series/%d?span=all", earlier.Goal.ID)
	one := fmt.Sprintf("/api/v1/goals/%d", repeat.Goal.ID)
	parent, wall := w.parent(t), w.wall(t)

	if got := firstOn(read[wire.Goal](t, parent, series).Tracks[0].Series); got >= jan.String() {
		t.Fatalf("a parent's series starts %s, want it to reach back before %s", got, jan)
	}
	if got := firstOn(read[wire.Goal](t, wall, series).Tracks[0].Series); got < jan.String() {
		t.Errorf("the wall's series reaches back to %s, through a goal it cannot see", got)
	}
	streak := func(c *apitest.Client) int {
		st := read[wire.Goal](t, c, one).Tracks[0].Streak
		if st == nil {
			t.Fatal("the track has no streak")
		}
		return st.Count
	}
	if p, k := streak(parent), streak(wall); k >= p {
		t.Errorf("the wall's streak is %d and a parent's %d: the hidden goal's windows were carried", k, p)
	}
	if got := read[wire.GoalDetail](t, parent, one); got.Before == nil || got.Before.ID != earlier.Goal.ID || got.ContinuesGoalID == nil {
		t.Errorf("a parent is not told what the repeat continues: before %+v, continues %v", got.Before, got.ContinuesGoalID)
	}
	if got := read[wire.GoalDetail](t, wall, one); got.Before != nil || got.ContinuesGoalID != nil || got.ContinuesKind != "" {
		t.Errorf("the wall is told of the goal it cannot see: before %+v, continues %v %q", got.Before, got.ContinuesGoalID, got.ContinuesKind)
	}
}

func TestMoreForParentsDoesNotFollowTheReadersFilters(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	open, hidden := goals.AContainer(t, w.db), goals.AContainer(t, w.db)
	goals.AHabit(t, w.db, goals.PlacedIn(open), titled("Out loud"), goals.ForEach(w.fi))
	goals.AHabit(t, w.db, goals.PlacedIn(hidden), titled("In private"), goals.ForEach(w.alex))
	w.forParents(t, goals.ContainerThing(hidden.ID))
	wall, parent := w.wall(t), w.parent(t)

	for _, q := range []string{
		"",
		fmt.Sprintf("?personId=%d", w.fi.ID),
		fmt.Sprintf("?personId=%d", w.wren.ID),
		"?state=closed",
		"?state=done",
		fmt.Sprintf("?containerId=%d", open.ID),
		"?from=2026-01-01&to=2026-02-01",
	} {
		if !read[wire.GoalList](t, wall, "/api/v1/goals"+q).IsMoreForParents {
			t.Errorf("list-goals%s: the wall is not told there is more for the parents", q)
		}
		if read[wire.GoalList](t, parent, "/api/v1/goals"+q).IsMoreForParents {
			t.Errorf("list-goals%s: a parent is told there is more", q)
		}
	}
}

func TestEntryListsMoreForParentsDoesNotFollowTheReadersFilters(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	open := goals.AContainer(t, w.db)
	hidden := goals.AContainer(t, w.db, goals.Inside(open)) // a hidden container inside the one the container route reads
	outLoud := goals.AHabit(t, w.db, goals.PlacedIn(open), titled("Out loud"), goals.ForEach(w.fi), goals.Target(quantity.Whole(1)))
	private := goals.AHabit(t, w.db, goals.PlacedIn(hidden), titled("In private"), goals.ForEach(w.alex), goals.Target(quantity.Whole(1)))
	goals.Logged(t, w.db, outLoud.Tracks[0], march10, quantity.Whole(1))
	goals.Logged(t, w.db, private.Tracks[0], march10.AddDays(-30), quantity.Whole(1))
	w.forParents(t, goals.ContainerThing(hidden.ID))
	wall, parent := w.wall(t), w.parent(t)

	routes := []string{"/api/v1/goal-entries", fmt.Sprintf("/api/v1/goal-containers/%d/entries", open.ID)}
	for _, route := range routes {
		for _, r := range []string{"", "from=2026-03-01&to=2026-03-10", "from=2026-02-01&to=2026-02-20", "from=2025-01-01&to=2025-02-01"} {
			for _, who := range []int64{0, w.fi.ID, w.wren.ID, w.alex.ID} {
				if who != 0 && route != routes[0] {
					continue // the container route takes no personId
				}
				var parts []string
				if r != "" {
					parts = append(parts, r)
				}
				if who != 0 {
					parts = append(parts, fmt.Sprintf("personId=%d", who))
				}
				q := ""
				if len(parts) > 0 {
					q = "?" + strings.Join(parts, "&")
				}
				if !read[wire.GoalEntryList](t, wall, route+q).IsMoreForParents {
					t.Errorf("%s%s: the wall is not told there is more for the parents", route, q)
				}
				if read[wire.GoalEntryList](t, parent, route+q).IsMoreForParents {
					t.Errorf("%s%s: a parent is told there is more", route, q)
				}
			}
		}
	}
}

func TestAHiddenArchivedGoalAloneDoesNotSetMoreForParentsOnTheEntryRoutes(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	open := goals.AContainer(t, w.db)
	hidden := goals.AContainer(t, w.db, goals.Inside(open)) // inside the one the container route reads
	goals.AHabit(t, w.db, goals.PlacedIn(open), titled("Out loud"), goals.ForEach(w.fi), goals.Target(quantity.Whole(1)))
	goals.AHabit(t, w.db, goals.PlacedIn(hidden), titled("Gone"), goals.ForEach(w.alex), goals.Target(quantity.Whole(1)), goals.With(archived))
	w.forParents(t, goals.ContainerThing(hidden.ID))
	wall := w.wall(t)

	for _, route := range []string{"/api/v1/goal-entries", fmt.Sprintf("/api/v1/goal-containers/%d/entries", open.ID)} {
		if read[wire.GoalEntryList](t, wall, route).IsMoreForParents {
			t.Errorf("%s: a hidden archived goal alone tells the wall there is more", route)
		}
	}
}
