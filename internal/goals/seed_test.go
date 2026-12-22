package goals

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// seedNow is the clock the seed's tests run at unless they say otherwise:
// Monday 14 December 2026, 10:05 in the household's zone.
var seedNow = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

// Seeded runs the Goals seed on a database that already holds the sample
// family, at the clock given, and returns the seed.Env it ran with. A test
// over the whole server calls it as Seeded(t, env.DB, env.Clock) after
// env.People(t). It takes the database and the clock rather than an
// apitest.Env because this package's own tests cannot import apitest (it
// imports the module list, which imports this package); a test in
// package goals_test reaches it all the same.
func Seeded(t testing.TB, db *store.DB, clk clock.Clock) *seed.Env {
	t.Helper()
	local, err := home.LocalNow(t.Context(), home.Deps{DB: db, Clock: clk})
	if err != nil {
		t.Fatal(err)
	}
	env := &seed.Env{DB: db, Clock: clk, Loc: local.Loc, Today: local.Today, W: local.Today.Monday()}
	if err := new(Service).Seed(t.Context(), env); err != nil {
		t.Fatal(err)
	}
	return env
}

// seedWorld is everything the seed wrote to Goals' tables, read back.
type seedWorld struct {
	env        *seed.Env
	containers []containerRow
	goals      []goalRow
	people     []goalPersonRow
	tracks     []trackRow
	steps      []stepRow
	entries    []entryRow
}

// seedOnce makes the sample family on a fresh database at a clock, runs the
// seed, and reads back what it wrote.
func seedOnce(t *testing.T, at time.Time) seedWorld {
	t.Helper()
	clk := clock.Fixed(at)
	db := storetest.OpenAt(t, clk)
	if _, err := seed.Family(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	return readSeeded(t, Seeded(t, db, clk))
}

// readSeeded reads back every row of Goals' tables.
func readSeeded(t *testing.T, env *seed.Env) seedWorld {
	t.Helper()
	ctx, db := t.Context(), env.DB
	w := seedWorld{env: env}
	var err error
	if w.containers, err = listContainers(ctx, db); err != nil {
		t.Fatal(err)
	}
	links, err := listGoalLinks(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, 0, len(links))
	for _, l := range links {
		g, err := getGoal(ctx, db, l.ID)
		if err != nil {
			t.Fatal(err)
		}
		w.goals = append(w.goals, g)
		ids = append(ids, l.ID)
	}
	if w.people, err = listGoalPeople(ctx, db, ids); err != nil {
		t.Fatal(err)
	}
	if w.tracks, err = listTracks(ctx, db, ids); err != nil {
		t.Fatal(err)
	}
	if w.steps, err = listSteps(ctx, db, ids); err != nil {
		t.Fatal(err)
	}
	if w.entries, err = listEntriesInRange(ctx, db, ids, dates.New(1900, 1, 1), dates.New(2200, 1, 1)); err != nil {
		t.Fatal(err)
	}
	return w
}

// owners is the ids of a goal's owners.
func (w seedWorld) owners(goalID int64) []int64 {
	var out []int64
	for _, p := range w.people {
		if p.GoalID == goalID && p.Role == roleOwner {
			out = append(out, p.PersonID)
		}
	}
	return out
}

// holds reports whether a container holds a goal or another container.
func (w seedWorld) holds(containerID int64) bool {
	for _, g := range w.goals {
		if g.ContainerID == containerID {
			return true
		}
	}
	for _, c := range w.containers {
		if c.ParentContainerID != nil && *c.ParentContainerID == containerID {
			return true
		}
	}
	return false
}

func TestTheSeedCoversTheScreens(t *testing.T) {
	t.Parallel()
	w := seedOnce(t, seedNow)
	today := w.env.Today

	registry, err := types.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	for _, ty := range registry.All() {
		if !slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.TypeKey == ty.Key }) {
			t.Errorf("no goal of the type %q", ty.Key)
		}
	}

	for _, r := range []score.Rhythm{
		score.RhythmEach, score.RhythmDay, score.RhythmWeek, score.RhythmMonth,
		score.RhythmQuarter, score.RhythmYear, score.RhythmWhole,
	} {
		if !slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.Rhythm == string(r) }) {
			t.Errorf("no goal paced by the %q rhythm", r)
		}
	}

	cases := map[string]bool{}
	for _, g := range w.goals {
		owners := len(w.owners(g.ID))
		switch {
		case g.Audience == audienceHousehold:
			cases["household"] = true
		case g.Tracking == trackingEach && owners > 1:
			cases["each"] = true
		case owners > 1:
			cases["shared"] = true
		case owners == 1:
			cases["one person"] = true
		}
	}
	for _, c := range []string{"one person", "each", "shared", "household"} {
		if !cases[c] {
			t.Errorf("no goal for %s", c)
		}
	}

	for _, outcome := range []string{"reached", "missed", "dropped", "replaced"} {
		if !slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.Outcome == outcome }) {
			t.Errorf("no goal closed as %q", outcome)
		}
	}

	checks := []struct {
		what string
		ok   bool
	}{
		{"an archived goal", slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.ArchivedAt != nil })},
		{"a series of two goals", slices.ContainsFunc(w.goals, func(g goalRow) bool {
			return g.ContinuesKind == "repeat" && g.ContinuesGoalID != nil
		})},
		{"a goal that replaced another", slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.ContinuesKind == "replacement" })},
		{"a goal with catch-up on", slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.IsCatchUp })},
		{"a habit on fixed days", slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.Weekdays != 0 })},
		{"a goal made today", slices.ContainsFunc(w.goals, func(g goalRow) bool { return g.StartOn == today })},
		{"a goal ending two years from today", slices.ContainsFunc(w.goals, func(g goalRow) bool {
			return !g.DueOn.IsZero() && g.DueOn.Sub(today) >= 730
		})},
		{"an open goal past its end date", slices.ContainsFunc(w.goals, func(g goalRow) bool {
			return g.ClosedOn.IsZero() && !g.DueOn.IsZero() && g.DueOn.Before(today)
		})},
		{"a goal begun more than a year ago", slices.ContainsFunc(w.goals, func(g goalRow) bool {
			return g.ClosedOn.IsZero() && today.Sub(g.StartOn) > 366
		})},
		{"a supporter", slices.ContainsFunc(w.people, func(p goalPersonRow) bool { return p.Role == "support" })},
		{"a step only a parent ticks", slices.ContainsFunc(w.steps, func(s stepRow) bool { return s.IsGate })},
		{"a countdown with no track", slices.ContainsFunc(w.goals, func(g goalRow) bool {
			return g.Shape == shapeDate && !slices.ContainsFunc(w.tracks, func(tr trackRow) bool { return tr.GoalID == g.ID })
		})},
		{"a count of 24 or less, for boxes", slices.ContainsFunc(w.tracks, func(tr trackRow) bool {
			g := w.goals[slices.IndexFunc(w.goals, func(g goalRow) bool { return g.ID == tr.GoalID })]
			return g.Shape == "total" && tr.TargetMilli != nil && *tr.TargetMilli <= 24_000 && g.Counting == "sum"
		})},
		{"a tree three levels deep", slices.ContainsFunc(w.containers, func(c containerRow) bool { return c.Depth == 3 })},
		{"a put-away container", slices.ContainsFunc(w.containers, func(c containerRow) bool { return !c.PutAwayOn.IsZero() })},
		{"an empty container", slices.ContainsFunc(w.containers, func(c containerRow) bool { return !w.holds(c.ID) })},
	}
	for _, c := range checks {
		if !c.ok {
			t.Errorf("no %s", c.what)
		}
	}

	// The put-away container's goals were closed on or before it was.
	for _, c := range w.containers {
		if c.PutAwayOn.IsZero() {
			continue
		}
		for _, g := range w.goals {
			if g.ContainerID == c.ID && (g.ClosedOn.IsZero() || g.ClosedOn.After(c.PutAwayOn)) {
				t.Errorf("%q is in a container put away on %s, but closed on %s", g.Title, c.PutAwayOn, g.ClosedOn)
			}
		}
	}
}

func TestTheSeedWritesNothingAfterToday(t *testing.T) {
	t.Parallel()
	for _, at := range []time.Time{seedNow, seedNow.AddDate(1, 0, 0), seedNow.AddDate(0, 0, 6)} {
		w := seedOnce(t, at)
		if len(w.entries) == 0 {
			t.Fatalf("at %s: no entries", at)
		}
		for _, e := range w.entries {
			if e.OnDate.After(w.env.Today) {
				t.Errorf("at %s: an entry dated %s, after today %s", at, e.OnDate, w.env.Today)
			}
			if e.CreatedAt.After(at) {
				t.Errorf("at %s: an entry written at %s, after the clock", at, e.CreatedAt)
			}
		}
		for _, g := range w.goals {
			if g.StartOn.After(w.env.Today) || g.ClosedOn.After(w.env.Today) || g.CreatedAt.After(at) {
				t.Errorf("at %s: %q starts %s, closes %s, made %s", at, g.Title, g.StartOn, g.ClosedOn, g.CreatedAt)
			}
		}
	}
}

func TestTheSeedNamesNoOne(t *testing.T) {
	t.Parallel()
	people, err := seed.Family(t.Context(), storetest.Open(t))
	if err != nil {
		t.Fatal(err)
	}
	// The platform's sample family, and the made-up one the design documents
	// and the fixtures use.
	names := make([]string, 0, 4+len(people))
	names = append(names, "Alex", "Jo", "Finn", "Wren")
	for _, p := range people {
		names = append(names, p.Name)
	}

	file, err := parser.ParseFile(token.NewFileSet(), "seed.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	literals := 0
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		literals++
		text, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Fatal(err)
		}
		words := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
		for _, name := range names {
			if slices.Contains(words, name) {
				t.Errorf("seed.go names %s: %q", name, text)
			}
		}
		return true
	})
	if literals == 0 {
		t.Fatal("found no string in seed.go")
	}
}

func TestAHouseholdEntryInTheSeedCreditsNobody(t *testing.T) {
	t.Parallel()
	w := seedOnce(t, seedNow)
	household := 0
	for _, g := range w.goals {
		if g.Audience != audienceHousehold {
			continue
		}
		for _, e := range w.entries {
			if e.GoalID != g.ID {
				continue
			}
			household++
			if e.PersonID != nil || e.RecordedByID == nil {
				t.Errorf("an entry of %q credits %v and was typed in by %v", g.Title, e.PersonID, e.RecordedByID)
			}
		}
	}
	if household == 0 {
		t.Fatal("the seed has no entry on a household goal")
	}
}

func TestTheSeedHidesOneContainer(t *testing.T) {
	t.Parallel()
	w := seedOnce(t, seedNow)
	rules, err := w.env.DB.VisibilityList(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 {
		t.Fatalf("%d visibility rules, want 2: %+v", len(rules), rules)
	}
	var hiddenContainer, hiddenGoal bool
	for _, r := range rules {
		if r.Audience != store.AudienceParents {
			t.Errorf("%s is shown to %q, want the parents", r.Thing, r.Audience)
		}
		for _, c := range w.containers {
			if r.Thing == containerThing(c.ID) {
				hiddenContainer = c.Depth == 1 && w.holds(c.ID)
			}
		}
		for _, g := range w.goals {
			if r.Thing == goalThing(g.ID) {
				// Its container is seen by everyone.
				hiddenGoal = !slices.ContainsFunc(rules, func(o store.VisibilityRule) bool {
					return o.Thing == containerThing(g.ContainerID)
				})
			}
		}
	}
	if !hiddenContainer || !hiddenGoal {
		t.Errorf("rules %+v: want one top container with goals in it, and one goal in a container everyone sees", rules)
	}
}

func TestTheSeedRunsTwiceOnTwoDatabases(t *testing.T) {
	t.Parallel()
	a, b := seedOnce(t, seedNow), seedOnce(t, seedNow)
	if da, db := a.digest(), b.digest(); da != db {
		t.Errorf("two runs at one clock differ:\n%s\n---\n%s", da, db)
	}
}

func TestTheSeedNeedsTwoParentsAndTwoKids(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(seedNow)
	db := storetest.OpenAt(t, clk)
	if _, err := db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#4c6ef5", Role: "parent", SortOrder: 1, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	local, err := home.LocalNow(t.Context(), home.Deps{DB: db, Clock: clk})
	if err != nil {
		t.Fatal(err)
	}
	env := &seed.Env{DB: db, Clock: clk, Loc: local.Loc, Today: local.Today, W: local.Today.Monday()}
	if err := new(Service).Seed(t.Context(), env); err == nil {
		t.Fatal("seeded a household of one")
	}
	if containers, err := listContainers(t.Context(), db); err != nil || len(containers) != 0 {
		t.Errorf("a refused seed left %d containers, %v", len(containers), err)
	}
}

// digest is what the seed wrote, without ids or the times rows were written:
// the same at one clock however often it runs.
func (w seedWorld) digest() string {
	var b strings.Builder
	title := map[int64]string{}
	for _, g := range w.goals {
		title[g.ID] = g.Title
	}
	for _, c := range w.containers {
		fmt.Fprintf(&b, "container %d %q %s %s %s\n", c.Depth, c.Name, c.StartOn, c.EndOn, c.PutAwayOn)
	}
	for _, g := range w.goals {
		fmt.Fprintf(&b, "goal %q %s %s %s %s %s %s %v %d\n", g.Title, g.TypeKey, g.Frame, g.Rhythm, g.StartOn, g.DueOn,
			g.Outcome, g.IsCatchUp, len(w.owners(g.ID)))
	}
	fmt.Fprintf(&b, "people %d tracks %d steps %d entries %d\n", len(w.people), len(w.tracks), len(w.steps), len(w.entries))
	for _, e := range w.entries {
		fmt.Fprintf(&b, "entry %q %s %d %v\n", title[e.GoalID], e.OnDate, e.ValueMilli.Reveal(), e.StepID != nil)
	}
	return b.String()
}
