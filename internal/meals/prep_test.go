package meals_test

import (
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// prepWorld is a household with a stew that has three prep steps, and the
// clients that matter to who may tick.
type prepWorld struct {
	env                       *apitest.Env
	today                     dates.Date
	recipe                    int64
	alex, jo, fi, wren        int64
	parent, wall, kidFi, kidW *apitest.Client
}

func newPrepWorld(t *testing.T) *prepWorld {
	t.Helper()
	env := moduletest.New(t)
	w := &prepWorld{env: env, today: todayOf(t, env)}
	w.alex, w.jo, w.fi, w.wren = env.Person(t, "Alex").ID, env.Person(t, "Jo").ID, env.Person(t, "Fi").ID, env.Person(t, "Wren").ID
	w.parent, w.wall, w.kidFi, w.kidW = env.AsParent(t), env.AsDevice(t), env.AsPerson(t, w.fi), env.AsPerson(t, w.wren)
	w.recipe = upsert(t, env, stew(nil))
	exec(t, env, `INSERT INTO meal_prep_templates (recipe_id, sort_order, text, days_before, at_time) VALUES
		($1, 0, 'Marinate the beef', 3, NULL), ($1, 1, 'Thaw the beef', 1, '09:00'), ($1, 2, 'Set the table', 0, '17:00')`, w.recipe)
	return w
}

func (w *prepWorld) plan(t *testing.T, offset int, body wire.SetMealPlanDay) []wire.MealPlanPrep {
	t.Helper()
	resp := putDay(t, w.parent, w.today.AddDays(offset), body)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.MealPlanDay](t, resp).Prep
}

func (w *prepWorld) prep(t *testing.T, offset int) []wire.MealPlanPrep {
	t.Helper()
	d := w.today.AddDays(offset)
	return readDays(t, w.wall, d, d)[0].Prep
}

func texts(steps []wire.MealPlanPrep) []string {
	out := make([]string, 0, len(steps))
	for _, s := range steps {
		out = append(out, s.Text)
	}
	return out
}

func tickPath(id int64) string {
	return "/api/v1/todos/mealPrep/" + strconv.FormatInt(id, 10) + "/done"
}

func givePath(id int64) string { return "/api/v1/meals/prep/" + strconv.FormatInt(id, 10) + "/person" }

func (w *prepWorld) todos(t *testing.T, c *apitest.Client) []wire.Todo {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/todos?source=mealPrep", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.TodoList](t, resp).Items
}

func TestPlanningCopiesThePrepStepsOntoTheirDays(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	got := w.plan(t, 2, wire.SetMealPlanDay{RecipeID: &w.recipe})
	// The marinade is three days before, which was yesterday: not copied.
	if want := []string{"Thaw the beef", "Set the table"}; !slices.Equal(texts(got), want) {
		t.Fatalf("steps = %v, want %v", texts(got), want)
	}
	if got[0].DoOn != w.today.AddDays(1).String() || got[0].AtTime != "09:00" || got[1].DoOn != w.today.AddDays(2).String() {
		t.Errorf("steps = %+v", got)
	}
	// A farther day gets all three.
	if far := w.plan(t, 5, wire.SetMealPlanDay{RecipeID: &w.recipe}); len(far) != 3 || far[0].DoOn != w.today.AddDays(2).String() {
		t.Errorf("far day = %+v", far)
	}
}

func TestReplanningAndClearingSettleTheCopiedSteps(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	other := upsert(t, w.env, stew(func(r *meals.SourceRecipe) { r.SourceID, r.Title = "mealie-soup", "Soup" }))
	exec(t, w.env, `INSERT INTO meal_prep_templates (recipe_id, text, days_before) VALUES ($1, 'Chop the onions', 0)`, other)
	first := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	if len(first) != 3 {
		t.Fatalf("first = %+v", first)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(first[1].ID), nil), http.StatusOK)

	steps := []struct {
		name string
		body wire.SetMealPlanDay
		want []string
	}{
		{
			"the same recipe again changes nothing",
			wire.SetMealPlanDay{RecipeID: &w.recipe, Note: str("Early")},
			[]string{"Marinate the beef", "Thaw the beef", "Set the table"},
		},
		{
			"another recipe takes the open steps and keeps the ticked one",
			wire.SetMealPlanDay{RecipeID: &other},
			[]string{"Thaw the beef", "Chop the onions"},
		},
		{
			"the first recipe back does not copy the ticked step twice",
			wire.SetMealPlanDay{RecipeID: &w.recipe},
			[]string{"Marinate the beef", "Thaw the beef", "Set the table"},
		},
		{"a title takes the open steps", wire.SetMealPlanDay{Title: str("Pizza night")}, []string{"Thaw the beef"}},
	}
	for _, c := range steps {
		got := texts(w.plan(t, 6, c.body))
		slices.Sort(got)
		want := slices.Clone(c.want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: steps = %v, want %v", c.name, got, want)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodDelete, dayPath(w.today.AddDays(6)), nil), http.StatusNoContent)
	if n := count(t, w.env, "meal_prep_steps"); n != 0 {
		t.Errorf("%d steps after the day was cleared, want 0", n)
	}
}

func TestEditingTheRecipesPrepOrSyncingLeavesPlannedDaysAlone(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	before := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	exec(t, w.env, `UPDATE meal_prep_templates SET text = 'Changed', days_before = 0 WHERE recipe_id = $1`, w.recipe)
	exec(t, w.env, `DELETE FROM meal_prep_templates WHERE text = 'Changed' AND at_time IS NULL`)
	// A sync that replaces the recipe's ingredients and steps rewrites their ids.
	upsert(t, w.env, stew(func(r *meals.SourceRecipe) { r.Steps = r.Steps[:1] }))
	after := w.prep(t, 6)
	if !slices.Equal(before, after) {
		t.Errorf("steps = %+v, want %+v", after, before)
	}
}

func TestAStepIsForTheOneGivenItThenTheDaysCookThenTheFamily(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	cook := w.jo
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &cook})
	person := func(offset, i int) int64 {
		p := w.prep(t, offset)[i].PersonID
		if p == nil {
			return 0
		}
		return *p
	}
	if person(6, 0) != w.jo || person(6, 2) != w.jo {
		t.Fatalf("with a cook: %+v", w.prep(t, 6))
	}
	resp := apitest.Do(t, w.parent, http.MethodPut, givePath(steps[1].ID), wire.GiveMealPrep{PersonID: &w.fi})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.MealPlanPrep](t, resp); got.PersonID == nil || *got.PersonID != w.fi || got.ID != steps[1].ID {
		t.Errorf("answer = %+v", got)
	}
	// The cook changes: only the steps nobody was given move.
	alex := w.alex
	w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &alex})
	if person(6, 0) != w.alex || person(6, 1) != w.fi || person(6, 2) != w.alex {
		t.Errorf("after the cook changed: %+v", w.prep(t, 6))
	}
	// A person who is removed leaves the step with the day's cook, then nobody.
	exec(t, w.env, `DELETE FROM people WHERE id = $1`, w.fi)
	if person(6, 1) != w.alex {
		t.Errorf("after the person was removed: %+v", w.prep(t, 6))
	}
	w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	if person(6, 0) != 0 || person(6, 1) != 0 {
		t.Errorf("with no cook: %+v", w.prep(t, 6))
	}
	// Taking it back to the cook is a request with no person.
	resp = apitest.Do(t, w.parent, http.MethodPut, givePath(steps[0].ID), wire.GiveMealPrep{PersonID: &w.jo})
	apitest.WantStatus(t, resp, http.StatusOK)
	resp = apitest.Do(t, w.parent, http.MethodPut, givePath(steps[0].ID), wire.GiveMealPrep{})
	if got := apitest.Decode[wire.MealPlanPrep](t, resp); got.PersonID != nil {
		t.Errorf("taken back = %+v", got)
	}
}

func TestWhoMayGiveAStep(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	ticked := steps[0].ID
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(ticked), nil), http.StatusOK)
	gone := int64(99999)
	cases := []struct {
		name   string
		client *apitest.Client
		id     int64
		person *int64
		status int
	}{
		{"a parent gives a step", w.parent, steps[1].ID, &w.fi, http.StatusOK},
		{"a kid may not", w.kidFi, steps[1].ID, &w.fi, http.StatusForbidden},
		{"the bare wall may not", w.wall, steps[1].ID, &w.fi, http.StatusForbidden},
		{"a step that is not there", w.parent, gone, &w.fi, http.StatusNotFound},
		{"a person who is not there", w.parent, steps[1].ID, &gone, http.StatusUnprocessableEntity},
		{"a step already ticked", w.parent, ticked, &w.fi, http.StatusConflict},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c.client, http.MethodPut, givePath(c.id), wire.GiveMealPrep{PersonID: c.person}), c.status)
		})
	}
}

func TestWhoMayTickAStepAndWhoIsCredited(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	cook := w.fi
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &cook})
	fiStep, familyStep := steps[0].ID, steps[1].ID
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, givePath(familyStep), wire.GiveMealPrep{PersonID: &w.wren}), http.StatusOK)
	// A day with no cook has a step that is the family's.
	other := w.plan(t, 7, wire.SetMealPlanDay{RecipeID: &w.recipe})
	family := other[0].ID
	type try struct {
		name   string
		client *apitest.Client
		method string
		id     int64
		body   any
		status int
	}
	cases := []try{
		{"a kid ticks their own", w.kidFi, http.MethodPut, fiStep, nil, http.StatusOK},
		{"a kid ticks it again", w.kidFi, http.MethodPut, fiStep, nil, http.StatusOK},
		{"a kid may not tick a sibling's", w.kidFi, http.MethodPut, familyStep, nil, http.StatusForbidden},
		{"a kid ticks the family's", w.kidW, http.MethodPut, family, nil, http.StatusOK},
		{"a parent ticks anyone's", w.parent, http.MethodPut, familyStep, nil, http.StatusOK},
		{"a parent ticks for the person named", w.parent, http.MethodPut, steps[2].ID, wire.TodoTickInput{PersonID: &w.fi}, http.StatusOK},
		{"a parent names the wrong person", w.parent, http.MethodPut, steps[2].ID, wire.TodoTickInput{PersonID: &w.wren}, http.StatusUnprocessableEntity},
		{"the bare wall is asked which of you", w.wall, http.MethodPut, other[1].ID, nil, http.StatusConflict},
		{"a step that is not there", w.parent, http.MethodPut, 99999, nil, http.StatusNotFound},
		{"a kid takes back their own", w.kidFi, http.MethodDelete, fiStep, nil, http.StatusOK},
		{"a kid takes it back again", w.kidFi, http.MethodDelete, fiStep, nil, http.StatusOK},
		{"a kid may not take back a sibling's", w.kidFi, http.MethodDelete, familyStep, nil, http.StatusForbidden},
	}
	published := w.env.Published(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c.client, c.method, tickPath(c.id), c.body), c.status)
		})
	}
	_ = published()
	// Ticking twice tells once; the second is a no-op.
	steps2 := w.plan(t, 8, wire.SetMealPlanDay{RecipeID: &w.recipe})
	_ = published()
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(steps2[0].ID), nil), http.StatusOK)
	first := published()
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(steps2[0].ID), nil), http.StatusOK)
	if again := published(); len(first) == 0 || len(again) != 0 {
		t.Errorf("first tick told %v, the repeat told %v", first, again)
	}
	var kind string
	for _, p := range first {
		if p == "meals.prep.ticked: meals,todos,people" {
			kind = p
		}
	}
	if kind == "" {
		t.Errorf("told %v", first)
	}
}

func TestTheListShowsStepsWithinFourteenDaysAndWhatWasTickedToday(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	exec(t, w.env, `INSERT INTO meal_prep_templates (recipe_id, text, days_before) VALUES ($1, 'Far off', 0)`, w.recipe)
	for _, offset := range []int{14, 15, 20} {
		w.plan(t, offset, wire.SetMealPlanDay{RecipeID: &w.recipe})
	}
	got := map[string]bool{}
	for _, td := range w.todos(t, w.wall) {
		got[td.Title+"@"+*td.DueOn] = true
		if td.Source != "mealPrep" {
			t.Errorf("source = %q", td.Source)
		}
	}
	// A step due on day 14 is in; one due on day 15 is not.
	in14 := "Far off@" + w.today.AddDays(14).String()
	in15 := "Far off@" + w.today.AddDays(15).String()
	if !got[in14] || got[in15] {
		t.Errorf("look-ahead: %v", got)
	}
	// A step ticked today is listed today and gone tomorrow, by the household's day.
	steps := w.plan(t, 3, wire.SetMealPlanDay{RecipeID: &w.recipe})
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(steps[len(steps)-1].ID), nil), http.StatusOK)
	find := func() *wire.Todo {
		for _, td := range w.todos(t, w.wall) {
			if td.ID == strconv.FormatInt(steps[len(steps)-1].ID, 10) {
				return &td
			}
		}
		return nil
	}
	if td := find(); td == nil || !td.Done {
		t.Fatalf("ticked today: %+v", td)
	}
	w.env.Clock.Advance(24 * time.Hour)
	if td := find(); td != nil {
		t.Errorf("ticked yesterday still listed: %+v", td)
	}
}

// leftOf is the number on a person's face.
func (w *prepWorld) leftOf(t *testing.T, person int64) int {
	t.Helper()
	resp := apitest.Do(t, w.wall, http.MethodGet, "/api/v1/people", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, p := range apitest.Decode[wire.PersonList](t, resp).People {
		if p.ID == person {
			return p.LeftCount
		}
	}
	return 0
}

// A step falls through its chain as people are made inactive: the one it was
// given to, the day's cook, the recipe's cook, the family. An inactive person
// is never named on the plan, never has it on a list or a face.
func TestAnInactivePersonIsNeverTheStepsPerson(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	exec(t, w.env, `UPDATE meal_recipes SET cook_person_id = $1 WHERE id = $2`, w.alex, w.recipe)
	cook := w.jo
	steps := w.plan(t, 0, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &cook})
	if len(steps) != 1 {
		t.Fatalf("steps = %+v", steps)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, givePath(steps[0].ID), wire.GiveMealPrep{PersonID: &w.fi}), http.StatusOK)
	cases := []struct {
		name     string
		retire   int64
		wantTodo int64
	}{
		{"given, day cook and recipe cook all active", 0, w.fi},
		{"the one it was given to is inactive", w.fi, w.jo},
		{"the day's cook is inactive too", w.jo, w.alex},
		{"the recipe's cook is inactive too", w.alex, 0},
	}
	everyone := []int64{w.alex, w.jo, w.fi, w.wren}
	for _, c := range cases {
		if c.retire != 0 {
			exec(t, w.env, `UPDATE people SET active = FALSE WHERE id = $1`, c.retire)
			everyone = slices.DeleteFunc(everyone, func(id int64) bool { return id == c.retire })
		}
		onPlan := w.prep(t, 0)[0].PersonID
		if (onPlan == nil) != (c.wantTodo == 0) || onPlan != nil && *onPlan != c.wantTodo {
			t.Errorf("%s: the plan names %v, want %d", c.name, onPlan, c.wantTodo)
		}
		items := w.todos(t, w.wall)
		if len(items) != 1 || items[0].PersonID != c.wantTodo {
			t.Errorf("%s: the list has %+v, want person %d", c.name, items, c.wantTodo)
		}
		for _, id := range everyone {
			want := 0
			if id == c.wantTodo {
				want = 1
			}
			if got := w.leftOf(t, id); got != want {
				t.Errorf("%s: person %d has %d left, want %d", c.name, id, got, want)
			}
		}
	}
}

func TestWhoMayTakeBackTheTickOfAFamilyStep(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	id := steps[0].ID
	cases := []struct {
		name   string
		ticker *apitest.Client
		undo   *apitest.Client
		status int
	}{
		{"the kid who ticked it takes it back", w.kidFi, w.kidFi, http.StatusOK},
		{"a sibling may not", w.kidFi, w.kidW, http.StatusForbidden},
		{"a kid may not take back a parent's", w.parent, w.kidFi, http.StatusForbidden},
		{"a parent takes back a kid's", w.kidFi, w.parent, http.StatusOK},
		{"a parent takes back a parent's", w.parent, w.parent, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c.ticker, http.MethodPut, tickPath(id), nil), http.StatusOK)
			apitest.WantStatus(t, apitest.Do(t, c.undo, http.MethodDelete, tickPath(id), nil), c.status)
			// Leave it open for the next row.
			apitest.Do(t, w.parent, http.MethodDelete, tickPath(id), nil)
		})
	}
}

func TestTheBareWallNamingAPersonCannotTick(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	apitest.WantStatus(t, apitest.Do(t, w.wall, http.MethodPut, tickPath(steps[0].ID), wire.TodoTickInput{PersonID: &w.fi}), http.StatusForbidden)
}

func TestTwoRequestsPlanningANewDayLeaveOneSetOfSteps(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	done := make(chan *http.Response, 2)
	for range 2 {
		go func() { done <- putDay(t, w.parent, w.today.AddDays(9), wire.SetMealPlanDay{RecipeID: &w.recipe}) }()
	}
	for range 2 {
		resp := <-done
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status %d", resp.StatusCode)
		}
	}
	if got := w.prep(t, 9); len(got) != 3 {
		t.Errorf("steps = %v, want three", texts(got))
	}
}

// TestAStepTellsTheTodosAndTheMealsWhateverIsDoneToIt holds that giving, ticking
// and un-ticking a step each publish both the to-do list and the dinner's own
// topic, so the dinner sheet and the Tonight tile follow.
func TestAStepTellsTheTodosAndTheMealsWhateverIsDoneToIt(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	step := w.plan(t, 4, wire.SetMealPlanDay{RecipeID: &w.recipe})[0].ID
	published := w.env.Published(t)
	_ = published()
	tests := []struct {
		name   string
		method string
		path   string
		body   any
		want   string
	}{
		{"it is given to a person", http.MethodPut, givePath(step), wire.GiveMealPrep{PersonID: &w.fi}, "meals.prep.given: meals,todos,people"},
		{"it is ticked", http.MethodPut, tickPath(step), nil, "meals.prep.ticked: meals,todos,people"},
		{"it is taken back", http.MethodDelete, tickPath(step), nil, "meals.prep.unticked: meals,todos,people"},
	}
	for _, tt := range tests {
		apitest.WantStatus(t, apitest.Do(t, w.parent, tt.method, tt.path, tt.body), http.StatusOK)
		if got := published(); !slices.Contains(got, tt.want) {
			t.Errorf("%s: told %v, want %q", tt.name, got, tt.want)
		}
	}
}

// canUntick on the plan is the answer the un-tick route gives, for every
// reader and every way a step can have been ticked.
func TestCanUntickIsWhatTheUntickRouteAnswers(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	family, given := steps[0].ID, steps[1].ID
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, givePath(given), wire.GiveMealPrep{PersonID: &w.fi}), http.StatusOK)
	token := w.env.AsService(t, "write")
	readers := []struct {
		name   string
		client *apitest.Client
	}{
		{"the ticker", w.kidFi}, {"a sibling", w.kidW}, {"a parent", w.parent}, {"the bare wall", w.wall}, {"a token", token},
	}
	canUntick := func(c *apitest.Client, id int64) bool {
		for _, s := range readDays(t, c, w.today.AddDays(6), w.today.AddDays(6))[0].Prep {
			if s.ID == id {
				return s.CanUntick
			}
		}
		t.Fatalf("step %d not on the plan", id)
		return false
	}
	// An open step can never be taken back.
	for _, r := range readers {
		if canUntick(r.client, family) {
			t.Errorf("%s: canUntick on an open step", r.name)
		}
	}
	steps2 := []struct {
		name   string
		id     int64
		ticker *apitest.Client
		gone   bool
	}{
		{"a family step ticked by a kid", family, w.kidFi, false},
		{"a family step ticked by a parent", family, w.parent, false},
		{"a person's step ticked by them", given, w.kidFi, false},
		{"a person's step ticked by a parent", given, w.parent, false},
		{"a step whose ticker is now inactive", family, w.kidW, true},
	}
	for _, c := range steps2 {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c.ticker, http.MethodPut, tickPath(c.id), nil), http.StatusOK)
			who := readers
			if c.gone {
				// Wren is gone: nobody signs in as them, and the parent goes
				// last because their take-back ends the row.
				exec(t, w.env, `UPDATE people SET active = FALSE WHERE id = $1`, w.wren)
				who = []struct {
					name   string
					client *apitest.Client
				}{readers[0], readers[3], readers[4], readers[2]}
			}
			for _, r := range who {
				flag := canUntick(r.client, c.id)
				resp := apitest.Do(t, r.client, http.MethodDelete, tickPath(c.id), nil)
				// The bare wall is asked which of you (409): the flag is true
				// there, as canTick is, because naming a person gets it done.
				allowed := resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusConflict
				if allowed != flag {
					t.Errorf("%s: canUntick %v but the route answered %d", r.name, flag, resp.StatusCode)
				}
				if resp.StatusCode == http.StatusOK && !c.gone {
					apitest.WantStatus(t, apitest.Do(t, c.ticker, http.MethodPut, tickPath(c.id), nil), http.StatusOK)
				}
			}
			apitest.Do(t, w.parent, http.MethodDelete, tickPath(c.id), nil)
		})
	}
}

func TestARefusedUntickSaysWhoCanTakeItBack(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, tickPath(steps[0].ID), nil), http.StatusOK)
	resp := apitest.Do(t, w.kidW, http.MethodDelete, tickPath(steps[0].ID), nil)
	if got := apitest.WantProblem(t, resp, http.StatusForbidden); !strings.Contains(got, "Only who ticked it can take that back.") {
		t.Errorf("problem = %q", got)
	}
}

// The refusals to a reader who sees a step but may not change it are the
// house's own 403: the same status, title and sentence as before they went
// through the kit, with no type.
func TestTheStepRefusalsAreUnchangedByteForByte(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe})
	apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, tickPath(steps[0].ID), nil), http.StatusOK)
	cases := []struct {
		name   string
		client *apitest.Client
		method string
		id     int64
		want   string
	}{
		{"taking back a sibling's tick", w.kidW, http.MethodDelete, steps[0].ID, "Only who ticked it can take that back."},
		{"ticking a step that is someone else's", w.kidW, http.MethodPut, steps[1].ID, "That one is someone else's."},
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, givePath(steps[1].ID), wire.GiveMealPrep{PersonID: &w.fi}), http.StatusOK)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := apitest.Do(t, c.client, c.method, tickPath(c.id), nil)
			apitest.WantStatus(t, resp, http.StatusForbidden)
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatal(err)
			}
			want := `{"title":"Forbidden","status":403,"detail":"` + c.want + `"}`
			if strings.TrimSpace(string(body)) != want {
				t.Errorf("body = %s, want %s", body, want)
			}
		})
	}
}
