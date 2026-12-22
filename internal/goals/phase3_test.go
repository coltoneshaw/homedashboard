package goals_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The phase's exit (P3.7): what phase 3 promised, proved through HTTP on the
// whole server, over the development seed unless a test says fixtures. The
// seed is run on the made-up family, whom it finds by role and order.

// seedDay is the day the seed is run on: Monday 14 December 2026.
var seedDay = dates.New(2026, 12, 14)

// seededWorld starts a server on the seed's day and runs the Goals seed.
func seededWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t, seedDay)
	goals.Seeded(t, w.db, w.env.Clock)
	return w
}

// seededGoals is every goal live today, as a parent reads them, by title.
func (w *world) seededGoals(t *testing.T) map[string]wire.Goal {
	t.Helper()
	out := map[string]wire.Goal{}
	for _, g := range read[wire.GoalList](t, w.parent(t), "/api/v1/goals").Goals {
		out[g.Title] = g
	}
	return out
}

// seededContainers is every container, as a parent reads them, by name.
func (w *world) seededContainers(t *testing.T) map[string]wire.GoalContainer {
	t.Helper()
	byName, _, _ := containers(t, w.parent(t), "?state=all")
	return byName
}

// reader is someone the server answers: a person, the wall or a token.
type reader struct {
	name   string
	client *apitest.Client
}

// get makes a GET and answers its status and body, whatever they are.
func get(t *testing.T, c *apitest.Client, path string) (int, string) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, path, nil)
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

// thisYear is a range under 400 days that holds the seed's recent entries.
const thisYear = "from=2026-01-01&to=2026-12-31"

// nineReads is the phase's nine read routes, aimed at one goal and one
// container.
func nineReads(g wire.Goal, containerID int64) []string {
	return []string{
		"/api/v1/goal-types",
		"/api/v1/goals",
		fmt.Sprintf("/api/v1/goals/%d", g.ID),
		fmt.Sprintf("/api/v1/goals/%d/entries?%s", g.ID, thisYear),
		"/api/v1/goal-entries?" + thisYear,
		fmt.Sprintf("/api/v1/goal-series/%d", g.SeriesID),
		"/api/v1/goal-containers?state=all",
		fmt.Sprintf("/api/v1/goal-containers/%d", containerID),
		fmt.Sprintf("/api/v1/goal-containers/%d/entries?%s", containerID, thisYear),
		"/api/v1/goal-lookback?" + thisYear,
		"/api/v1/goal-put-away",
	}
}

// refusedWrites sends the three writes of P6.2 so that each is refused, 422,
// 409 or a 404 for what the reader may not see, and answers "status detail"
// for each. A missing id is the yardstick for what a reader may not see.
func refusedWrites(t *testing.T, c *apitest.Client, containerID, goalID int64) []string {
	t.Helper()
	out := make([]string, 0, 3)
	for _, r := range []struct {
		method, path string
		in           any
	}{
		// 422: a line that answers nothing.
		{http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", containerID), map[string]any{"goals": []any{map[string]any{"goalId": goalID}}}},
		// 409: bringing back what is not put away.
		{http.MethodDelete, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", containerID), nil},
		// 409 for a goal with no end, 422 for an end before the start.
		{http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/repeat", goalID), map[string]any{"dueOn": "1999-01-01"}},
	} {
		resp := apitest.Do(t, c, r.method, r.path, r.in)
		b, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		var p struct {
			Detail string `json:"detail"`
		}
		_ = json.Unmarshal(b, &p)
		out = append(out, fmt.Sprintf("%d %s", resp.StatusCode, p.Detail))
	}
	return out
}

// putRule sets who may see a thing, as a parent through the API.
func (w *world) putRule(t *testing.T, thing string, in wire.VisibilityInput) {
	t.Helper()
	resp := apitest.Do(t, w.parent(t), http.MethodPut, "/api/v1/visibility/"+url.PathEscape(thing), in)
	if resp.StatusCode >= http.StatusMultipleChoices {
		t.Fatalf("put-visibility %s: %d", thing, resp.StatusCode)
	}
}

// valuesOf is what a goal's tracks hold in numbers, to compare two readers.
func valuesOf(t *testing.T, g wire.Goal) string {
	t.Helper()
	type values struct {
		Amounts *wire.GoalAmounts
		Running *wire.GoalRunning
		Series  []wire.GoalPoint
		Cells   []wire.GoalCell
	}
	out := make([]values, 0, len(g.Tracks))
	for i := range g.Tracks {
		tr := &g.Tracks[i]
		out = append(out, values{tr.Amounts, tr.Running, tr.Series, tr.Cells})
	}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAGoalIsSeenByWhoItIsFor(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	seeded, places := w.seededGoals(t), w.seededContainers(t)
	piano, swim, stretch := seeded["Practice piano"], seeded["Swim once a week"], seeded["Stretch three times a week"]
	outside := places["Getting outside"]
	if piano.ID == 0 || swim.ID == 0 || stretch.ID == 0 || outside.ID == 0 {
		t.Fatal("the seed no longer holds the goals and the container this test reads")
	}

	w.putRule(t, goals.GoalThing(piano.SeriesID), wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.finn.ID}})
	w.putRule(t, goals.ContainerThing(outside.ID), wire.VisibilityInput{Audience: "parents"})
	w.putRule(t, goals.GoalThing(swim.SeriesID), wire.VisibilityInput{Audience: "everyone"})

	alex := w.parent(t)
	swimWhole := valuesOf(t, read[wire.Goal](t, alex, fmt.Sprintf("/api/v1/goals/%d", swim.ID)))
	missingGoal := refused(t, alex, "/api/v1/goals/99999999", http.StatusNotFound)
	missingSkips := refused(t, alex, "/api/v1/goal-skips?goalId=99999999", http.StatusNotFound)
	missingSeries := refused(t, alex, "/api/v1/goal-series/99999999", http.StatusNotFound)
	missingContainer := refused(t, alex, "/api/v1/goal-containers/99999999", http.StatusNotFound)

	for _, r := range []struct {
		reader
		seesPiano, isParent bool
	}{
		{reader{"Alex", alex}, true, true},
		{reader{"Finn", w.env.AsPerson(t, w.finn.ID)}, true, false},
		{reader{"Wren", w.env.AsPerson(t, w.wren.ID)}, false, false},
		{reader{"the wall", w.wall(t)}, false, false},
		{reader{"a read token", w.env.AsService(t, "read")}, false, false},
		{reader{"a write token", w.env.AsService(t, "write")}, false, false},
		{reader{"an admin token", w.env.AsService(t, "admin")}, true, true},
	} {
		t.Run(r.name, func(t *testing.T) {
			c := r.client
			// One goal, its entries and its series: seen whole, or a 404 like a missing id.
			for _, tc := range []struct {
				path, missing string
				sees          bool
			}{
				{fmt.Sprintf("/api/v1/goals/%d", piano.ID), missingGoal, r.seesPiano},
				{fmt.Sprintf("/api/v1/goals/%d/entries?%s", piano.ID, thisYear), missingGoal, r.seesPiano},
				{fmt.Sprintf("/api/v1/goal-skips?goalId=%d", piano.ID), missingSkips, r.seesPiano},
				{fmt.Sprintf("/api/v1/goal-skips?goalId=%d", stretch.ID), missingSkips, r.isParent},
				{fmt.Sprintf("/api/v1/goal-series/%d", piano.SeriesID), missingSeries, r.seesPiano},
				{fmt.Sprintf("/api/v1/goals/%d", stretch.ID), missingGoal, r.isParent},
				{fmt.Sprintf("/api/v1/goal-series/%d", stretch.SeriesID), missingSeries, r.isParent},
				{fmt.Sprintf("/api/v1/goal-containers/%d", outside.ID), missingContainer, r.isParent},
				{fmt.Sprintf("/api/v1/goal-containers/%d/entries?%s", outside.ID, thisYear), missingContainer, r.isParent},
				{fmt.Sprintf("/api/v1/goals/%d", swim.ID), missingGoal, true},
			} {
				if tc.sees {
					read[json.RawMessage](t, c, tc.path)
				} else if got := refused(t, c, tc.path, http.StatusNotFound); got != tc.missing {
					t.Errorf("%s answers %q, a missing id %q", tc.path, got, tc.missing)
				}
			}

			list := read[wire.GoalList](t, c, "/api/v1/goals")
			listed := titles(list.Goals)
			if slices.Contains(listed, piano.Title) != r.seesPiano || slices.Contains(listed, stretch.Title) != r.isParent {
				t.Errorf("list-goals holds %q", listed)
			}
			for _, g := range list.Goals {
				if g.Title == swim.Title && (len(g.ContainerPath) == 0) == r.isParent {
					t.Errorf("Swim's path is %v; it is empty exactly when its container is hidden", g.ContainerPath)
				}
			}
			for _, td := range read[wire.TodoList](t, c, "/api/v1/todos?source=goal&date="+march10.String()).Items {
				if td.Title == stretch.Title && !r.isParent {
					t.Errorf("the to-do list hands %s a parents-only ask %q", r.name, td.Title)
				}
				if td.Title == piano.Title && !r.seesPiano {
					t.Errorf("the to-do list hands %s the ask %q", r.name, td.Title)
				}
			}
			everyEntry := read[wire.GoalEntryList](t, c, "/api/v1/goal-entries?"+thisYear)
			var onPiano, onStretch bool
			for _, e := range everyEntry.Entries {
				onPiano = onPiano || (e.GoalID != nil && *e.GoalID == piano.ID)
				onStretch = onStretch || (e.GoalID != nil && *e.GoalID == stretch.ID)
			}
			if onPiano != r.seesPiano || onStretch != r.isParent {
				t.Errorf("list-all-goal-entries holds piano %v and stretch %v", onPiano, onStretch)
			}
			_, names, _ := containers(t, c, "?state=all")
			if slices.Contains(names, "Getting outside") != r.isParent || slices.Contains(names, "Time with the kids") != r.isParent {
				t.Errorf("the tree is %q", names)
			}
			if got := valuesOf(t, read[wire.Goal](t, c, fmt.Sprintf("/api/v1/goals/%d", swim.ID))); got != swimWhole {
				t.Errorf("Swim's values are not whole:\n%s\nwant\n%s", got, swimWhole)
			}

			// No answer names what was left out.
			hidden := []string{}
			if !r.seesPiano {
				hidden = append(hidden, piano.Title)
			}
			if !r.isParent {
				hidden = append(hidden, "Getting outside", "Time with the kids", stretch.Title)
			}
			for _, path := range append(nineReads(swim, outside.ID), nineReads(piano, places["2026"].ID)...) {
				_, body := get(t, c, path)
				for _, name := range hidden {
					if strings.Contains(body, name) {
						t.Errorf("%s names %q", path, name)
					}
				}
			}
			if status, _ := get(t, c, "/api/v1/visibility"); (status == http.StatusOK) != r.isParent {
				t.Errorf("GET /visibility answers %d", status)
			}

			// The writes of put away and do again answer what a missing id does
			// for a reader who may not see the thing, and never name it.
			missing := refusedWrites(t, c, 99999999, 99999999)
			for _, tc := range []struct {
				what         string
				containerID  int64
				goalID       int64
				sees         bool
				mustNotNames []string
			}{
				{"a parents-only container and goal", outside.ID, stretch.ID, r.isParent, []string{"Getting outside", stretch.Title}},
				{"Finn's piano goal", places["2026"].ID, piano.ID, r.seesPiano && r.isParent, []string{piano.Title}},
			} {
				got := refusedWrites(t, c, tc.containerID, tc.goalID)
				for i, a := range got {
					if tc.sees && !r.isParent {
						continue
					}
					if !tc.sees && a != missing[i] {
						t.Errorf("%s, write %d: answers %q, a missing id %q", tc.what, i, a, missing[i])
					}
					for _, name := range tc.mustNotNames {
						if !tc.sees && strings.Contains(a, name) {
							t.Errorf("%s, write %d: names %q", tc.what, i, name)
						}
					}
				}
			}
		})
	}
}

func TestTheWallIsToldThereIsMore(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	parent, wall := w.parent(t), w.wall(t)
	all := read[wire.GoalList](t, parent, "/api/v1/goals")
	some := read[wire.GoalList](t, wall, "/api/v1/goals")

	// What the wall is not sent, and the tracks it holds under each container.
	seen := titles(some.Goals)
	var leftOut []string
	tracksOut, under := 0, map[int64]int{}
	for _, g := range all.Goals {
		if slices.Contains(seen, g.Title) {
			continue
		}
		leftOut = append(leftOut, g.Title)
		tracksOut += len(g.Tracks)
		for _, c := range g.ContainerPath {
			under[c.ID] += len(g.Tracks)
		}
	}
	slices.Sort(leftOut)
	if want := []string{"Date night once a month", "Plan the birthday surprises"}; !slices.Equal(leftOut, want) {
		t.Fatalf("the wall is not sent %q, want %q", leftOut, want)
	}
	if !some.IsMoreForParents || all.IsMoreForParents {
		t.Errorf("list-goals flag: the wall %v, a parent %v", some.IsMoreForParents, all.IsMoreForParents)
	}
	if got := tracksCounted(all.Rollup) - tracksCounted(some.Rollup); got != tracksOut {
		t.Errorf("a parent's counts are larger by %d tracks, want %d", got, tracksOut)
	}

	everything, _, parentMore := containers(t, parent, "")
	shown, names, wallMore := containers(t, wall, "")
	if slices.Contains(names, "For the parents") || !wallMore {
		t.Errorf("the wall's tree is %q, more %v", names, wallMore)
	}
	if _, ok := everything["For the parents"]; !ok || parentMore {
		t.Errorf("a parent's tree holds For the parents %v, more %v", ok, parentMore)
	}
	for name, c := range shown {
		if got := tracksCounted(everything[name].Rollup) - tracksCounted(c.Rollup); got != under[c.ID] {
			t.Errorf("%s: a parent's roll-up is larger by %d tracks, want %d", name, got, under[c.ID])
		}
	}
}

// lockedBuffer is a log the server writes from many goroutines.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestNoAmountInALogOrAnEvent(t *testing.T) {
	t.Parallel()
	const (
		targetSentinel = 8614307
		entrySentinel  = 5291743
		noteSentinel   = "Quokka marmalade under the stairs"
	)
	var logged lockedBuffer
	noTime := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	log := slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: noTime}))
	env := moduletest.New(t, apitest.WithLog(log))
	w := &world{env: env, db: env.DB}
	w.alex, w.jo, w.finn, w.wren = goals.TheFamily(t, env.DB)
	w.setToday(march10)
	published := env.Published(t)

	shelf := goals.AContainer(t, w.db, goals.Named("Shelf"))
	big := goals.ACount(t, w.db, goals.PlacedIn(shelf), goals.Target(quantity.Whole(targetSentinel)))
	note := goals.EntryOpt(func(e *goals.EntryRow) { e.Note = noteSentinel })
	goals.Logged(t, w.db, big.Tracks[0], dates.New(2027, 3, 2), quantity.Whole(entrySentinel), note)
	secret := goals.ACount(t, w.db, goals.PlacedIn(shelf), goals.Target(quantity.Whole(targetSentinel)))
	w.forParents(t, goals.GoalThing(secret.Goal.ID))
	bigGoal := read[wire.Goal](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", big.Goal.ID))

	readers := []*apitest.Client{
		w.parent(t), w.env.AsPerson(t, w.finn.ID), w.env.AsPerson(t, w.wren.ID), w.wall(t),
		w.env.AsService(t, "read"), w.env.AsService(t, "write"), w.env.AsService(t, "admin"),
	}
	for _, c := range readers {
		for _, path := range nineReads(bigGoal, shelf.ID) {
			get(t, c, path)
		}
	}
	// An ask ticked from the to-do list, its to-do and its date: no amount in any.
	ask := goals.ACount(t, w.db, goals.ForEach(w.finn), goals.Target(quantity.Whole(targetSentinel)),
		goals.With(func(g *goals.GoalRow) { g.Frame, g.DueOn = "by_date", dates.New(2027, 3, 20) }))
	_ = ask
	var asks strings.Builder
	for _, c := range readers {
		_, todos := get(t, c, "/api/v1/todos?source=goal&date="+march10.String())
		_, cal := get(t, c, "/api/v1/calendar/events?from=2027-03-01&to=2027-07-31")
		asks.WriteString(todos + cal)
	}
	// The refused writes of put away and do again, and the list, hold no amount.
	var puts strings.Builder
	for _, c := range readers {
		for _, a := range refusedWrites(t, c, shelf.ID, big.Goal.ID) {
			puts.WriteString(a)
		}
		_, list := get(t, c, "/api/v1/goal-put-away")
		puts.WriteString(list)
	}
	asks.WriteString(puts.String())
	id := goalTodoIDs(t, w.parent(t))
	if len(id) == 0 {
		t.Fatal("the ask is not on the to-do list")
	} else {
		apitest.WantStatus(t, tick(t, w.env.AsPerson(t, w.finn.ID), id[0], march10, 0), http.StatusOK)
	}
	for _, tc := range []struct {
		path   string
		status int
	}{
		{fmt.Sprintf("/api/v1/goals/%d", secret.Goal.ID), http.StatusNotFound},
		{"/api/v1/goal-entries?from=2026-01-01&to=2027-03-10", http.StatusUnprocessableEntity},
		{"/api/v1/goal-entries?from=2027-02-30&to=2027-03-10", http.StatusUnprocessableEntity},
	} {
		if status, _ := get(t, w.wall(t), tc.path); status != tc.status {
			t.Errorf("%s answers %d, want %d", tc.path, status, tc.status)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent(t), http.MethodPut, "/api/v1/modules/goals/settings",
		wire.ModuleSettings{Settings: json.RawMessage(`{"keepStreaks":false,"pushAfter":3,"behindAfter":5}`)}), http.StatusOK)

	_, logs := get(t, w.parent(t), "/api/v1/logs")
	_, notices := get(t, w.parent(t), "/api/v1/notices")
	events := strings.Join(published(), "\n")
	if events == "" {
		t.Error("nothing was published: the changed setting should have been")
	}
	for _, where := range []struct{ name, text string }{
		{"the asks and dates", asks.String()}, {"the server's log", logged.String()}, {"GET /logs", logs}, {"the events", events}, {"GET /notices", notices},
	} {
		for _, sentinel := range []string{
			"8614307", "8,614,307", "8614307000", "5291743", "5,291,743", "5291743000", noteSentinel,
		} {
			if strings.Contains(where.text, sentinel) {
				t.Errorf("%s holds %q", where.name, sentinel)
			}
		}
	}
}

func TestTheWallAtThreeClocks(t *testing.T) {
	t.Parallel()
	made := dates.New(2026, 12, 15)
	w := newWorld(t, made)
	home := goals.AContainer(t, w.db, goals.Named("This year"))
	books := goals.ACount(t, w.db, goals.PlacedIn(home), goals.With(func(g *goals.GoalRow) {
		g.StartOn, g.DueOn = made, dates.New(2027, 12, 31)
	}))
	wall := w.wall(t)

	for _, tc := range []struct {
		name   string
		today  dates.Date
		log    []dates.Date
		health string
		label  string
	}{
		{"the day it is made", made, nil, "none", "Not started"},
		{"in June, ahead of the pace", dates.New(2027, 6, 15), []dates.Date{
			dates.New(2027, 1, 10), dates.New(2027, 2, 10), dates.New(2027, 3, 10), dates.New(2027, 4, 10),
			dates.New(2027, 5, 10), dates.New(2027, 6, 1), dates.New(2027, 6, 10),
		}, "on_track", "On track"},
		{"in January, past its end with nothing more done", dates.New(2028, 1, 15), nil, "behind", "Overdue"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, day := range tc.log {
				goals.Logged(t, w.db, books.Tracks[0], day, quantity.Whole(1))
			}
			w.setToday(tc.today)
			list := read[wire.GoalList](t, wall, "/api/v1/goals")
			if len(list.Goals) != 1 {
				t.Fatalf("on %s the wall reads %q, want the one goal", tc.today, titles(list.Goals))
			}
			g := list.Goals[0]
			if g.State != "active" || g.Tracks[0].Health != tc.health || g.Tracks[0].HealthLabel != tc.label {
				t.Errorf("on %s it reads %s, %s %q; want active, %s %q",
					tc.today, g.State, g.Tracks[0].Health, g.Tracks[0].HealthLabel, tc.health, tc.label)
			}
		})
	}
}

func TestALongGoalKeepsOneStreak(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	swim := w.seededGoals(t)["Swim once a week"]
	parent := w.parent(t)

	goal := read[wire.Goal](t, parent, fmt.Sprintf("/api/v1/goals/%d", swim.ID))
	start, err := dates.Parse(goal.StartOn)
	if err != nil {
		t.Fatal(err)
	}
	if start.Year == seedDay.Year {
		t.Fatalf("Swim starts %s, inside the seed's year: it no longer crosses a 1 January", start)
	}
	weeks := seedDay.Monday().Sub(start) / 7
	if s := goal.Tracks[0].Streak; s == nil || s.Count != weeks {
		t.Errorf("the streak is %+v, want %d: every whole week since %s", s, weeks, start)
	}

	seenIDs := map[int64]bool{}
	for _, span := range []string{"from=2025-10-01&to=2026-05-31", "from=2026-06-01&to=2026-12-31"} {
		for _, e := range read[wire.GoalEntryList](t, parent, fmt.Sprintf("/api/v1/goals/%d/entries?%s", swim.ID, span)).Entries {
			if seenIDs[e.ID] {
				t.Errorf("entry %d is in both ranges", e.ID)
			}
			seenIDs[e.ID] = true
		}
	}
	// One swim in each whole week; this week's falls tomorrow, and the seed
	// writes nothing after today.
	if len(seenIDs) != weeks {
		t.Errorf("the two ranges hold %d entries, want the whole history, %d", len(seenIDs), weeks)
	}
}

func TestThresholdsChangeAStatus(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	parent := w.parent(t)
	ball := w.seededGoals(t)["Kick a ball in the park"]
	kids := w.seededContainers(t)["Time with the kids"]
	health := func() string {
		t.Helper()
		return read[wire.Goal](t, parent, fmt.Sprintf("/api/v1/goals/%d", ball.ID)).Tracks[0].Health
	}
	counts := func() wire.GoalHealthCounts {
		t.Helper()
		return read[wire.GoalContainerDetail](t, parent, fmt.Sprintf("/api/v1/goal-containers/%d", kids.ID)).Rollup.Counts
	}

	before := counts()
	if got := health(); got != "push" || before.Push != 1 {
		t.Fatalf("two weeks missed reads %s, the container's push count %d; want push and 1", got, before.Push)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/goals/settings",
		wire.ModuleSettings{Settings: json.RawMessage(`{"keepStreaks":true,"pushAfter":3,"behindAfter":5}`)}), http.StatusOK)

	after := counts()
	if got := health(); got != "on_track" {
		t.Errorf("with push after three, two weeks missed reads %s, want on_track", got)
	}
	want := before
	want.Push--
	want.OnTrack++
	if after != want {
		t.Errorf("the container's counts moved from %+v to %+v, want %+v", before, after, want)
	}
}

func TestGoalsSwitchedOff(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	parent := w.parent(t)
	swim := w.seededGoals(t)["Swim once a week"]
	outside := w.seededContainers(t)["Getting outside"]
	goalThings := func() int {
		t.Helper()
		n := 0
		for _, th := range read[wire.Visibility](t, parent, "/api/v1/visibility").Things {
			if th.Module == "goals" {
				n++
			}
		}
		return n
	}

	for _, tc := range []struct {
		on     bool
		status int
	}{{false, http.StatusNotFound}, {true, http.StatusOK}} {
		t.Run(fmt.Sprintf("on %v", tc.on), func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/goals",
				map[string]bool{"isEnabled": tc.on}), http.StatusOK)
			for _, path := range nineReads(swim, outside.ID) {
				if status, _ := get(t, parent, path); status != tc.status {
					t.Errorf("%s answers %d, want %d", path, status, tc.status)
				}
			}
			if n := goalThings(); (n > 0) != tc.on {
				t.Errorf("GET /visibility lists %d things of Goals", n)
			}
		})
	}
}

func goalTodoIDs(t *testing.T, c *apitest.Client) []string {
	t.Helper()
	items := read[wire.TodoList](t, c, "/api/v1/todos?source=goal&date="+march10.String()).Items
	ids := make([]string, 0, len(items))
	for _, td := range items {
		ids = append(ids, td.ID)
	}
	return ids
}
