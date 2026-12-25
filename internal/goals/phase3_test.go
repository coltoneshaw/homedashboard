package goals_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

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
	}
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

	w.putRule(t, goals.GoalThing(piano.SeriesID), wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.fi.ID}})
	w.putRule(t, goals.ContainerThing(outside.ID), wire.VisibilityInput{Audience: "parents"})
	w.putRule(t, goals.GoalThing(swim.SeriesID), wire.VisibilityInput{Audience: "everyone"})

	alex := w.parent(t)
	swimWhole := valuesOf(t, read[wire.Goal](t, alex, fmt.Sprintf("/api/v1/goals/%d", swim.ID)))
	missingGoal := refused(t, alex, "/api/v1/goals/99999999", http.StatusNotFound)
	missingSeries := refused(t, alex, "/api/v1/goal-series/99999999", http.StatusNotFound)
	missingContainer := refused(t, alex, "/api/v1/goal-containers/99999999", http.StatusNotFound)

	for _, r := range []struct {
		reader
		seesPiano, isParent bool
	}{
		{reader{"Alex", alex}, true, true},
		{reader{"Fi", w.env.AsPerson(t, w.fi.ID)}, true, false},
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
			for _, path := range append(nineReads(swim, outside.ID), nineReads(piano, places["Family life"].ID)...) {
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

func TestNoAmountInALogOrAnEvent(t *testing.T) {
	t.Parallel()
	const (
		targetSentinel = 8614307
		entrySentinel  = 5291743
		noteSentinel   = "Quokka marmalade under the stairs"
	)
	var logged apitest.LogBuffer
	noTime := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	log := slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug, ReplaceAttr: noTime}))
	env := moduletest.New(t, apitest.WithLog(log))
	w := &world{env: env, db: env.DB}
	w.alex, w.jo, w.fi, w.wren = goals.TheFamily(t, env.DB)
	w.setToday(march10)
	published := env.Published(t)

	shelf := goals.AContainer(t, w.db, goals.Named("Shelf"))
	big := goals.ACount(t, w.db, goals.PlacedIn(shelf), goals.Target(quantity.Whole(targetSentinel)))
	note := goals.EntryOpt(func(e *goals.EntryRow) { e.Note = noteSentinel })
	goals.Logged(t, w.db, big.Tracks[0], dates.New(2027, 3, 2), quantity.Whole(entrySentinel), note)
	secret := goals.ACount(t, w.db, goals.PlacedIn(shelf), goals.Target(quantity.Whole(targetSentinel)))
	w.forParents(t, goals.GoalThing(secret.Goal.SeriesID))
	bigGoal := read[wire.Goal](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", big.Goal.ID))

	readers := []*apitest.Client{
		w.parent(t), w.env.AsPerson(t, w.fi.ID), w.env.AsPerson(t, w.wren.ID), w.wall(t),
		w.env.AsService(t, "read"), w.env.AsService(t, "write"), w.env.AsService(t, "admin"),
	}
	for _, c := range readers {
		for _, path := range nineReads(bigGoal, shelf.ID) {
			get(t, c, path)
		}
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
		{"the server's log", logged.String()}, {"GET /logs", logs}, {"the events", events}, {"GET /notices", notices},
	} {
		for _, sentinel := range []string{
			"8614307", "8,614,307", "8614307000", "5291743", "5,291,743", "5291743000", noteSentinel,
		} {
			if apitest.HoldsValue(where.text, sentinel) {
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

// point is a number with a decimal place in it.
var point = regexp.MustCompile(`\d\.\d`)

// TestTheSeedIsGeneric holds the seed to what any family can keep: no
// container is named for a year, and no sentence shows a decimal point
// where the goal's unit has no decimals.
func TestTheSeedIsGeneric(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	t.Run("no container is named for a year", func(t *testing.T) {
		for name := range w.seededContainers(t) {
			if _, err := strconv.Atoi(name); err == nil {
				t.Errorf("a container is named %q", name)
			}
		}
	})
	t.Run("amounts show the goal's own decimals", func(t *testing.T) {
		for _, g := range w.seededGoals(t) {
			for _, tr := range g.Tracks {
				sentences := []string{tr.Standing, tr.StandingInWords, tr.LastLabel}
				if tr.Running != nil {
					sentences = append(sentences, tr.Running.Label, tr.Running.LabelInWords)
				}
				if tr.Pace != nil {
					sentences = append(sentences, tr.Pace.Text, tr.Pace.TextInWords, tr.Pace.Short)
				}
				if tr.Ask != nil {
					sentences = append(sentences, tr.Ask.Text, tr.Ask.TextInWords, tr.Ask.Short)
				}
				if tr.Streak != nil {
					sentences = append(sentences, tr.Streak.Label)
				}
				for _, s := range sentences {
					if g.Unit.Decimals == 0 && point.MatchString(s) {
						t.Errorf("%q: %q has a decimal point and the unit has none", g.Title, s)
					}
				}
			}
		}
	})
}

func TestAGoalSaysWhenItWasAdded(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	swim := w.seededGoals(t)["Swim once a week"]
	parent := w.parent(t)

	one := read[wire.Goal](t, parent, fmt.Sprintf("/api/v1/goals/%d", swim.ID))
	at, err := time.Parse(time.RFC3339, one.CreatedAt)
	if err != nil || !strings.HasSuffix(one.CreatedAt, "Z") || at.IsZero() {
		t.Fatalf("createdAt %q is not an instant in UTC (%v)", one.CreatedAt, err)
	}
	for _, g := range read[wire.GoalList](t, parent, "/api/v1/goals").Goals {
		if g.ID == swim.ID && g.CreatedAt != one.CreatedAt {
			t.Errorf("the list says %q, the one-goal read %q", g.CreatedAt, one.CreatedAt)
		}
	}
}

// "Start the streak again" is isStreakKept, asked only when how often changes
// (decision M1): false counts the streak from today and the record still reads
// back, true keeps it, and on any other change it is refused.
func TestTheStreakIsAskedAboutOnlyWhenHowOftenChanges(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	swim := w.seededGoals(t)["Swim once a week"]
	parent := w.parent(t)
	path := fmt.Sprintf("/api/v1/goals/%d", swim.ID)
	streak := func() int {
		s := read[wire.Goal](t, parent, path).Tracks[0].Streak
		if s == nil {
			return 0
		}
		return s.Count
	}
	kept := streak()
	if kept < 3 {
		t.Fatalf("the seeded streak is %d, too short to show a restart", kept)
	}
	no, yes := false, true
	each, week := "each", "week"
	for _, tc := range []struct {
		name   string
		change wire.GoalChange
		status int
		short  bool // the streak is shorter than the seeded one
	}{
		{"asked with no change of how often", wire.GoalChange{IsStreakKept: &no}, http.StatusUnprocessableEntity, false},
		{"asked with the same pace", wire.GoalChange{Rhythm: &week, IsStreakKept: &no}, http.StatusUnprocessableEntity, false},
		{"asked beside words only", wire.GoalChange{Why: new("Still here."), IsStreakKept: &yes}, http.StatusUnprocessableEntity, false},
		{"left out when how often changes", wire.GoalChange{Rhythm: &each}, http.StatusOK, false},
		{"start again when how often changes", wire.GoalChange{Rhythm: &week, IsStreakKept: &no}, http.StatusOK, true},
		{"left out afterwards keeps the restart", wire.GoalChange{Why: new("Again.")}, http.StatusOK, true},
		{"keep when how often changes", wire.GoalChange{Rhythm: &each, IsStreakKept: &yes}, http.StatusOK, false},
	} {
		apitest.WantStatus(t, send(t, parent, http.MethodPatch, path, tc.change), tc.status)
		if got := streak(); (got < kept) != tc.short {
			t.Errorf("%s: the streak is %d, seeded %d", tc.name, got, kept)
		}
	}
	for _, client := range map[string]*apitest.Client{"a kid": w.env.AsPerson(t, w.fi.ID), "the wall": w.wall(t)} {
		apitest.WantStatus(t, send(t, client, http.MethodPatch, path, wire.GoalChange{Rhythm: &week, IsStreakKept: &no}), http.StatusForbidden)
	}
}

// A target or a rhythm that changes is judged from the start of the next
// window: a week already gone keeps the outcome it had, and so does the streak
// (decision REV11). What was replaced is kept, with who changed it.
func TestAChangeIsJudgedFromTheNextWindow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func() wire.GoalChange
		field  string
	}{
		{"a target far out of reach", func() wire.GoalChange { return wire.GoalChange{TargetMilli: new(int64(900_000))} }, "target_milli"},
		{"a target far below what was done", func() wire.GoalChange { return wire.GoalChange{TargetMilli: new(int64(1_000))} }, "target_milli"},
		{"a pace", func() wire.GoalChange { return wire.GoalChange{Rhythm: new("each")} }, "rhythm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := seededWorld(t)
			walk := w.seededGoals(t)["Walk 15 miles a week"]
			parent := w.parent(t)
			path := fmt.Sprintf("/api/v1/goals/%d", walk.ID)
			before := read[wire.Goal](t, parent, path).Tracks[0]
			if before.Record == nil || len(before.Record.Marks) < 3 {
				t.Fatalf("the seeded goal has no history to keep: %+v", before.Record)
			}
			apitest.WantStatus(t, send(t, parent, http.MethodPatch, path, tc.change()), http.StatusOK)
			after := read[wire.Goal](t, parent, path).Tracks[0]
			if !reflect.DeepEqual(after.Record.Marks, before.Record.Marks) {
				t.Errorf("a finished week was judged again:\nbefore %+v\nafter  %+v", before.Record.Marks, after.Record.Marks)
			}
			if !reflect.DeepEqual(after.Streak, before.Streak) {
				t.Errorf("the streak moved: before %+v, after %+v", before.Streak, after.Streak)
			}
			rows := goals.RevisionsOf(t, w.db, walk.ID)
			if len(rows) == 0 {
				t.Fatal("nothing was kept of what was replaced")
			}
			for _, r := range rows {
				if r.Field != tc.field {
					t.Errorf("kept a %s revision, want %s", r.Field, tc.field)
				}
				if !r.EffectiveOn.After(seedDay) {
					t.Errorf("takes effect on %s, want after today %s: the window under way is judged as it was", r.EffectiveOn, seedDay)
				}
				if r.CreatedByID == nil {
					t.Error("who changed it was not kept")
				}
			}
		})
	}
}

// A target that waits for the next window says so in words, with the unit the
// goal counts in, and says nothing before it is changed.
func TestATargetThatWaitsSaysSo(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	walk := w.seededGoals(t)["Walk 15 miles a week"]
	parent := w.parent(t)
	path := fmt.Sprintf("/api/v1/goals/%d", walk.ID)
	if got := read[wire.Goal](t, parent, path).Tracks[0].Amounts.Next; got != "" {
		t.Errorf("before a change it says %q", got)
	}
	apitest.WantStatus(t, send(t, parent, http.MethodPatch, path, wire.GoalChange{TargetMilli: new(int64(20_000))}), http.StatusOK)
	after := read[wire.Goal](t, parent, path).Tracks[0]
	if want := "20 miles from next week"; after.Amounts.Next != want {
		t.Errorf("Next = %q, want %q", after.Amounts.Next, want)
	}
	if after.Amounts.TargetMilli == nil || *after.Amounts.TargetMilli != 20_000 {
		t.Errorf("the target set is %v, want 20000", after.Amounts.TargetMilli)
	}
}

func TestANoChangeWritesNoRevision(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	walk := w.seededGoals(t)["Walk 15 miles a week"]
	path := fmt.Sprintf("/api/v1/goals/%d", walk.ID)
	apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{Why: new("Out.")}), http.StatusOK)
	if rows := goals.RevisionsOf(t, w.db, walk.ID); len(rows) != 0 {
		t.Errorf("%d revisions written for words alone", len(rows))
	}
}

// What a revision keeps is the number the change found when it held the goal,
// so two changes in turn keep the first target and then the second.
func TestEachRevisionKeepsWhatItFound(t *testing.T) {
	t.Parallel()
	w := seededWorld(t)
	walk := w.seededGoals(t)["Walk 15 miles a week"]
	path := fmt.Sprintf("/api/v1/goals/%d", walk.ID)
	first := read[wire.Goal](t, w.parent(t), path).Tracks[0].Amounts.TargetMilli
	if first == nil {
		t.Fatal("the seeded goal has no target")
	}
	for _, to := range []int64{20_000, 25_000} {
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{TargetMilli: &to}), http.StatusOK)
	}
	var kept []int64
	for _, r := range goals.RevisionsOf(t, w.db, walk.ID) {
		if r.Field == "target_milli" && r.OldMilli != nil {
			kept = append(kept, r.OldMilli.Reveal())
		}
	}
	if want := []int64{*first, 20_000}; !reflect.DeepEqual(kept, want) {
		t.Errorf("revisions kept %v, want %v", kept, want)
	}
}
