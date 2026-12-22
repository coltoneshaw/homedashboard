package home_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// monday is Monday 2026-12-14 at 10:05 in Chicago.
var monday = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

// fakeSource is a to-do source that answers from a list.
type fakeSource struct {
	key     string
	todos   []home.Todo
	err     error
	queries []home.TodoQuery
	changes []fakeChange
}

type fakeChange struct {
	id   string
	on   dates.Date
	done bool
	by   auth.Principal
}

func (f *fakeSource) Key() string { return f.key }

func (f *fakeSource) Todos(_ context.Context, q home.TodoQuery) ([]home.Todo, error) {
	f.queries = append(f.queries, q)
	return f.todos, f.err
}

func (f *fakeSource) SetDone(_ context.Context, id string, on dates.Date, done bool, _ int64, by auth.Principal) (home.TodoChange, error) {
	f.changes = append(f.changes, fakeChange{id, on, done, by})
	for _, t := range f.todos {
		if t.ID == id {
			t.Done = done
			return home.TodoChange{Todo: t, StarsAdded: t.Stars}, nil
		}
	}
	return home.TodoChange{}, store.ErrNotFound
}

type fixture struct {
	deps   home.Deps
	db     *store.DB
	clk    *clock.Manual
	bus    *events.Bus
	colton store.Person
	philip store.Person
}

func newFixture(t *testing.T, sources ...home.TodoSource) *fixture {
	t.Helper()
	clk := clock.Fixed(monday)
	db := storetest.OpenAt(t, clk)
	log := slog.New(slog.DiscardHandler)
	bus := events.NewBus(clk, log)
	f := &fixture{db: db, clk: clk, bus: bus}
	f.deps = home.Deps{DB: db, Clock: clk, Bus: bus, Log: log, Src: &home.Sources{Todos: sources}}

	// Philip sorts before Colton here, so the test shows the order comes from
	// sort_order and not from ids or names.
	var err error
	f.colton, err = db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Colton", Initial: "C", Color: "#9ec9ff", Role: "parent", SortOrder: 2, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.philip, err = db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Philip", Initial: "P", Color: "#9be7b8", Role: "kid", SortOrder: 1, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func titles(todos []home.Todo) []string {
	out := make([]string, 0, len(todos))
	for _, t := range todos {
		out = append(out, t.Title)
	}
	return out
}

func TestListTodosAggregatesAndOrders(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c, p := f.colton.ID, f.philip.ID
	chores := &fakeSource{key: "chore", todos: []home.Todo{
		{Source: "chore", ID: "2", Title: "C chore second", PersonID: c, Due: home.DueToday, DayPart: home.DayPartAnytime, Order: 2},
		{Source: "chore", ID: "1", Title: "C chore first", PersonID: c, Due: home.DueToday, DayPart: home.DayPartAnytime, Order: 1, Done: true},
		{Source: "chore", ID: "3", Title: "P chore evening", PersonID: p, Due: home.DueToday, DayPart: home.DayPartEvening},
		{Source: "chore", ID: "4", Title: "P chore morning", PersonID: p, Due: home.DueLater, DayPart: home.DayPartMorning},
	}}
	tasks := &fakeSource{key: "task", todos: []home.Todo{
		{Source: "task", ID: "9", Title: "C task", PersonID: c, Due: home.DueToday, DayPart: home.DayPartAnytime},
	}}
	meals := &fakeSource{key: "mealPrep", todos: []home.Todo{
		{Source: "mealPrep", ID: "5", Title: "C thaw the chicken", PersonID: c, Due: home.DueToday, DayPart: home.DayPartAnytime},
		{Source: "mealPrep", ID: "6", Title: "C marinate tonight", PersonID: c, Due: home.DueToday, DayPart: home.DayPartEvening},
	}}
	goals := &fakeSource{key: "goal", todos: []home.Todo{
		{Source: "goal", ID: "7", Title: "C goal item", PersonID: c, Due: home.DueToday, DayPart: home.DayPartAnytime},
		{Source: "goal", ID: "8", Title: "P read", PersonID: p, Due: home.DueToday, DayPart: home.DayPartEvening},
	}}
	// Registered in the real order (chores, tasks, meals, goals), which is
	// not the order they are shown in.
	f.deps.Src.Todos = []home.TodoSource{chores, tasks, meals, goals}

	viewer := auth.Principal{Kind: auth.KindDevice, DeviceID: 1}
	date := dates.MustParse("2026-12-14")
	got, err := home.ListTodos(t.Context(), f.deps, home.TodoQuery{Date: date, Viewer: viewer}, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		// Philip first (sort order), by day part, then goal before chore.
		"P chore morning", "P read", "P chore evening",
		// Colton: anytime goal, task, meal prep, chores in their own order
		// (done ones keep their place), then the evening.
		"C goal item", "C task", "C thaw the chicken", "C chore first", "C chore second", "C marinate tonight",
	}
	if !slices.Equal(titles(got), want) {
		t.Fatalf("order:\n got %q\nwant %q", titles(got), want)
	}

	// Every source was asked once, for that date and viewer.
	for _, src := range []*fakeSource{chores, tasks, meals, goals} {
		if len(src.queries) != 1 || src.queries[0].Date != date || src.queries[0].Viewer != viewer {
			t.Errorf("%s was asked %+v", src.key, src.queries)
		}
	}

	// Narrowed to a person: passed on to the sources and enforced here too.
	got, err = home.ListTodos(t.Context(), f.deps, home.TodoQuery{Date: date, PersonID: p}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(titles(got), []string{"P chore morning", "P read", "P chore evening"}) {
		t.Fatalf("for Philip: %q", titles(got))
	}
	if chores.queries[1].PersonID != p {
		t.Errorf("the person was not passed on: %+v", chores.queries[1])
	}

	// Narrowed to a source: the others are not even asked.
	got, err = home.ListTodos(t.Context(), f.deps, home.TodoQuery{Date: date}, "mealPrep")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(titles(got), []string{"C thaw the chicken", "C marinate tonight"}) {
		t.Fatalf("for mealPrep: %q", titles(got))
	}
	if len(chores.queries) != 2 || len(meals.queries) != 3 {
		t.Errorf("asked chores %d times and meals %d", len(chores.queries), len(meals.queries))
	}
}

func TestListTodosEdges(t *testing.T) {
	t.Parallel()
	f := newFixture(t)

	// No sources at all, and no Sources at all.
	got, err := home.ListTodos(t.Context(), f.deps, home.TodoQuery{}, "")
	if err != nil || len(got) != 0 {
		t.Fatalf("no sources: %v %v", got, err)
	}
	none := f.deps
	none.Src = nil
	if got, err := home.ListTodos(t.Context(), none, home.TodoQuery{}, ""); err != nil || len(got) != 0 {
		t.Fatalf("nil Sources: %v %v", got, err)
	}

	// A todo for someone who is not in the household sorts last instead of
	// vanishing; a source nobody listed sorts after the known ones.
	f.deps.Src.Todos = []home.TodoSource{
		&fakeSource{key: "chore", todos: []home.Todo{
			{Source: "chore", Title: "ghost", PersonID: 999},
			{Source: "chore", Title: "chore", PersonID: f.colton.ID},
		}},
		&fakeSource{key: "new", todos: []home.Todo{{Source: "new", Title: "new", PersonID: f.colton.ID}}},
	}
	got, err = home.ListTodos(t.Context(), f.deps, home.TodoQuery{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(titles(got), []string{"chore", "new", "ghost"}) {
		t.Fatalf("got %q", titles(got))
	}

	// One source failing fails the list: half a list would read as done.
	boom := errors.New("boom")
	f.deps.Src.Todos = append(f.deps.Src.Todos, &fakeSource{key: "task", err: boom})
	if _, err := home.ListTodos(t.Context(), f.deps, home.TodoQuery{}, ""); !errors.Is(err, boom) {
		t.Fatalf("a failing source: %v", err)
	}
}

func TestSetTodoDoneGoesToItsSource(t *testing.T) {
	t.Parallel()
	chores := &fakeSource{key: "chore", todos: []home.Todo{{Source: "chore", ID: "4-1", Title: "Bins", Stars: 1}}}
	tasks := &fakeSource{key: "task"}
	f := newFixture(t, chores, tasks)
	by := auth.Principal{Kind: auth.KindPIN, PersonID: f.colton.ID, Role: "parent"}
	on := dates.MustParse("2026-12-14")

	change, err := home.SetTodoDone(t.Context(), f.deps, "chore", "4-1", on, true, 0, by)
	if err != nil {
		t.Fatal(err)
	}
	if !change.Todo.Done || change.StarsAdded != 1 {
		t.Fatalf("change: %+v", change)
	}
	if len(chores.changes) != 1 || chores.changes[0] != (fakeChange{"4-1", on, true, by}) || len(tasks.changes) != 0 {
		t.Fatalf("chores got %+v, tasks got %+v", chores.changes, tasks.changes)
	}

	if _, err := home.SetTodoDone(t.Context(), f.deps, "chore", "nope", on, true, 0, by); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("an unknown id: %v", err)
	}
	if _, err := home.SetTodoDone(t.Context(), f.deps, "pets", "1", on, true, 0, by); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("an unknown source: %v", err)
	}
}

func TestLeftCounts(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	c, p := f.colton.ID, f.philip.ID
	f.deps.Src.Todos = []home.TodoSource{
		&fakeSource{key: "chore", todos: []home.Todo{
			{Source: "chore", PersonID: c, Due: home.DueToday},
			{Source: "chore", PersonID: c, Due: home.DueToday, Done: true}, // done
			{Source: "chore", PersonID: c, Due: home.DueLater},             // not today
			{Source: "chore", PersonID: c, Due: home.DueMonth},             // not pressing
			{Source: "chore", PersonID: p, Due: home.DueToday, Done: true},
		}},
		&fakeSource{key: "task", todos: []home.Todo{
			{Source: "task", PersonID: c, Due: home.DueToday},
		}},
	}
	left, err := home.LeftCounts(t.Context(), f.deps, dates.MustParse("2026-12-14"), auth.Principal{})
	if err != nil {
		t.Fatal(err)
	}
	if left[c] != 2 {
		t.Errorf("Colton has %d left, want 2", left[c])
	}
	if n, ok := left[p]; ok || n != 0 {
		t.Errorf("Philip has finished: %d %v", n, ok)
	}

	if got := home.CountLeft(nil); len(got) != 0 {
		t.Errorf("CountLeft(nil) = %v", got)
	}
}

// TestATodoOfEqualOwners: a to-do that belongs to Alex and Jo equally is in
// the list asked for either, counted left for both, and listed once for all.
func TestATodoOfEqualOwners(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	alex, jo := f.colton.ID, f.philip.ID
	f.deps.Src.Todos = []home.TodoSource{&fakeSource{key: "goal", todos: []home.Todo{{
		Source: "goal", ID: "9", Title: "Read together", PersonID: alex, OwnerIDs: []int64{alex, jo},
		NeedsPerson: true, Due: home.DueToday,
	}}}}
	for _, who := range []int64{alex, jo} {
		got, err := home.ListTodos(t.Context(), f.deps, home.TodoQuery{PersonID: who}, "")
		if err != nil || len(got) != 1 {
			t.Fatalf("for %d: %v, %v", who, got, err)
		}
	}
	all, err := home.ListTodos(t.Context(), f.deps, home.TodoQuery{}, "")
	if err != nil || len(all) != 1 {
		t.Fatalf("for everyone: %v, %v", all, err)
	}
	left := home.CountLeft(all)
	if left[alex] != 1 || left[jo] != 1 || len(left) != 2 {
		t.Fatalf("left: %v", left)
	}
}

func TestLights(t *testing.T) {
	t.Parallel()
	earn := func(person int64, amount int) store.StarEntry {
		e := store.StarEntry{Kind: "earn", Amount: amount}
		if person != 0 {
			e.PersonID = &person
		}
		return e
	}
	const c, h, p = 1, 2, 3

	tests := []struct {
		name    string
		balance int
		earns   []store.StarEntry // newest first
		want    []int64           // oldest first
	}{
		{"nothing", 0, nil, []int64{}},
		{"an adjustment only", 8, nil, []int64{0, 0, 0, 0, 0, 0, 0, 0}},
		{
			"an adjustment plus two earns", 8 + 1 + 3,
			[]store.StarEntry{earn(p, 3), earn(c, 1)},
			[]int64{0, 0, 0, 0, 0, 0, 0, 0, c, p, p, p},
		},
		{
			// 4 earned, 20 spent on a spin from a bank of 24, then refunded:
			// the balance is back to 24 and the newest stars are still the
			// earners'.
			"a refund", 24,
			[]store.StarEntry{earn(h, 2), earn(c, 2)},
			[]int64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, c, c, h, h},
		},
		{
			"order is oldest first", 3,
			[]store.StarEntry{earn(p, 1), earn(h, 1), earn(c, 1)},
			[]int64{c, h, p},
		},
		{
			// More earned than is left in the bank (some was spent): the
			// newest earns are the ones still lit.
			"earns beyond the balance", 2,
			[]store.StarEntry{earn(p, 1), earn(h, 3), earn(c, 5)},
			[]int64{h, p},
		},
		{
			"one earn cut by the balance", 2,
			[]store.StarEntry{earn(c, 5)},
			[]int64{c, c},
		},
		{
			"never more than twenty", 57,
			[]store.StarEntry{earn(p, 15), earn(c, 15)},
			[]int64{c, c, c, c, c, p, p, p, p, p, p, p, p, p, p, p, p, p, p, p},
		},
		{"an earn nobody in particular made", 1, []store.StarEntry{earn(0, 1)}, []int64{0}},
		{"a negative balance is none", -3, []store.StarEntry{earn(c, 2)}, []int64{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := home.Lights(tt.balance, tt.earns)
			if got == nil || !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			if want := min(max(tt.balance, 0), 20); len(got) != want {
				t.Fatalf("%d lights for a balance of %d, want %d", len(got), tt.balance, want)
			}
		})
	}
}

func TestBank(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := t.Context()
	apply := func(e store.StarEntry) {
		t.Helper()
		err := f.db.InTx(ctx, func(tx store.Tx) error {
			_, err := f.db.StarsApplyTx(ctx, tx, e)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	bank, err := home.Bank(ctx, f.deps)
	if err != nil {
		t.Fatal(err)
	}
	if bank.Balance != 0 || bank.SpinCost != 20 || bank.StarsToSpin != 20 || bank.AddedThisWeek != 0 || len(bank.Lights) != 0 {
		t.Fatalf("an empty bank: %+v", bank)
	}

	loc := time.FixedZone("CST", -6*60*60)
	thisMonday := time.Date(2026, time.December, 14, 0, 0, 0, 0, loc)
	apply(store.StarEntry{Kind: "adjust", Amount: 8, Note: "Carried over", CreatedAt: thisMonday.AddDate(0, 0, -14)})
	// Sunday 23:59 local is last week, though it is already Monday in UTC.
	apply(store.StarEntry{Kind: "earn", Amount: 1, PersonID: &f.colton.ID, CreatedAt: thisMonday.Add(-time.Minute)})
	apply(store.StarEntry{Kind: "earn", Amount: 3, PersonID: &f.philip.ID, CreatedAt: thisMonday.Add(8 * time.Hour)})

	bank, err = home.Bank(ctx, f.deps)
	if err != nil {
		t.Fatal(err)
	}
	c, p := f.colton.ID, f.philip.ID
	if bank.Balance != 12 || bank.StarsToSpin != 8 || bank.AddedThisWeek != 3 {
		t.Fatalf("bank: %+v", bank)
	}
	if !slices.Equal(bank.Lights, []int64{0, 0, 0, 0, 0, 0, 0, 0, c, p, p, p}) {
		t.Fatalf("lights: %v", bank.Lights)
	}

	// Enough for a spin: nothing more to earn, never a negative number.
	apply(store.StarEntry{Kind: "adjust", Amount: 15})
	bank, _ = home.Bank(ctx, f.deps)
	if bank.Balance != 27 || bank.StarsToSpin != 0 || len(bank.Lights) != 20 {
		t.Fatalf("a full bank: %+v", bank)
	}
}

func TestLocalNow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	local, err := home.LocalNow(t.Context(), f.deps)
	if err != nil {
		t.Fatal(err)
	}
	if local.Today.String() != "2026-12-14" || local.Monday().String() != "2026-12-14" ||
		local.Loc.String() != "America/Chicago" || local.Now.Hour() != 10 || local.Settings.IdleSeconds != 90 {
		t.Fatalf("local: %+v", local)
	}

	// 23:30 on Sunday in Chicago is already Monday in UTC; today is local.
	f.clk.Set(time.Date(2026, time.December, 21, 5, 30, 0, 0, time.UTC))
	local, _ = home.LocalNow(t.Context(), f.deps)
	if local.Today.String() != "2026-12-20" || local.Monday().String() != "2026-12-14" {
		t.Fatalf("late on Sunday: today %s, Monday %s", local.Today, local.Monday())
	}
}

func TestDayJobPublishesOncePerLocalMidnight(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := t.Context()
	job := home.DayJob(f.deps)
	if job.Name != "day.changed" || job.Every != time.Minute {
		t.Fatalf("job: %+v", job)
	}
	events, cancel := f.bus.Subscribe()
	defer cancel()
	published := func() []string {
		select {
		case e := <-events:
			if e.Type != "day.changed" {
				t.Fatalf("unexpected event %+v", e)
			}
			return e.Topics
		default:
			return nil
		}
	}

	// The first run only remembers the date.
	if err := job.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got := published(); got != nil {
		t.Fatalf("the first run published %v", got)
	}

	// The rest of Monday, in Chicago: nothing. 05:59 UTC on Tuesday is still
	// Monday evening there.
	for _, at := range []time.Time{monday.Add(time.Minute), time.Date(2026, time.December, 15, 5, 59, 0, 0, time.UTC)} {
		f.clk.Set(at)
		if err := job.Run(ctx); err != nil {
			t.Fatal(err)
		}
		if got := published(); got != nil {
			t.Fatalf("at %v the day has not changed, but %v was published", at, got)
		}
	}

	// Local midnight.
	f.clk.Set(time.Date(2026, time.December, 15, 6, 0, 0, 0, time.UTC))
	if err := job.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got := published(); !slices.Equal(got, []string{"todos", "calendar", "meals", "goals", "themes"}) {
		t.Fatalf("at midnight: %v", got)
	}
	// Once only.
	f.clk.Advance(time.Minute)
	if err := job.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got := published(); got != nil {
		t.Fatalf("a second run on the same day published %v", got)
	}

	// A server that was down for three days says so once when it is back.
	f.clk.Advance(72 * time.Hour)
	if err := job.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if got := published(); got == nil {
		t.Fatal("nothing published after days away")
	}
	if got := published(); got != nil {
		t.Fatal("published twice for one change of day")
	}

	state, err := f.db.WorkerStateGet(ctx, "day.changed")
	if err != nil {
		t.Fatal(err)
	}
	if string(state.Data) != `{"date": "2026-12-18"}` || !state.LastRunAt.Equal(f.clk.Now()) {
		t.Fatalf("stored state: %s at %v", state.Data, state.LastRunAt)
	}
}

func TestPlannedIntegrations(t *testing.T) {
	t.Parallel()
	list := home.PlannedIntegrations()
	if len(list) != 9 {
		t.Fatalf("%d planned integrations, want 9", len(list))
	}
	seen := map[string]bool{}
	for _, i := range list {
		if !outside.ValidKey(i.Key) || i.Name == "" || i.Detail == "" || seen[i.Key] {
			t.Errorf("integration: %+v", i)
		}
		seen[i.Key] = true
	}
}

func TestRefusedIsItsSentence(t *testing.T) {
	t.Parallel()
	err := error(home.Refused{Msg: "Not enough stars yet"})
	if err.Error() != "Not enough stars yet" {
		t.Fatal(err)
	}
	if r, ok := errors.AsType[home.Refused](err); !ok || r.Msg != "Not enough stars yet" {
		t.Fatalf("got %+v", r)
	}
}

// A module a parent has switched off has nothing for anyone to do: its
// to-dos leave the list and the left counts, and cannot be ticked.
func TestSwitchedOffModulesHaveNoTodos(t *testing.T) {
	t.Parallel()
	chores := &fakeSource{key: "chore", todos: []home.Todo{{Source: "chore", ID: "4-1", Title: "Bins", Due: home.DueToday}}}
	tasks := &fakeSource{key: "task", todos: []home.Todo{{Source: "task", ID: "9", Title: "Call the dentist", Due: home.DueToday}}}
	f := newFixture(t, chores, tasks)
	// Chores can be switched off; People is core, so its tasks are not in the map.
	f.deps.Src.TodoModule = map[string]string{"chore": "chores"}
	for _, todos := range [][]home.Todo{chores.todos, tasks.todos} {
		todos[0].PersonID = f.colton.ID
	}
	ctx := t.Context()
	by := auth.Principal{Kind: auth.KindPIN, PersonID: f.colton.ID, Role: "parent"}
	on := dates.MustParse("2026-12-14")
	q := home.TodoQuery{Date: on, Viewer: by}

	if err := f.db.ModuleSwitch(ctx, "chores", false); err != nil {
		t.Fatal(err)
	}
	got, err := home.ListTodos(ctx, f.deps, q, "")
	if err != nil || !slices.Equal(titles(got), []string{"Call the dentist"}) {
		t.Fatalf("with chores off: %v, %v", titles(got), err)
	}
	if len(chores.queries) != 0 {
		t.Fatalf("a switched-off source was asked: %+v", chores.queries)
	}
	left, err := home.LeftCounts(ctx, f.deps, on, by)
	if err != nil || left[f.colton.ID] != 1 {
		t.Fatalf("left with chores off: %v, %v", left, err)
	}
	if _, err := home.SetTodoDone(ctx, f.deps, "chore", "4-1", on, true, 0, by); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("ticking a switched-off module's todo: %v, want ErrNotFound", err)
	}

	if err := f.db.ModuleSwitch(ctx, "chores", true); err != nil {
		t.Fatal(err)
	}
	got, err = home.ListTodos(ctx, f.deps, q, "")
	if err != nil || len(got) != 2 {
		t.Fatalf("with chores back on: %v, %v", titles(got), err)
	}
}
