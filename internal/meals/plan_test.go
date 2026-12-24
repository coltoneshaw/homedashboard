package meals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const planPath = "/api/v1/meals/plan"

func dayPath(d dates.Date) string { return planPath + "/" + d.String() }

// todayOf is the household's today on the test clock.
func todayOf(t *testing.T, env *apitest.Env) dates.Date {
	t.Helper()
	s, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return dates.In(env.Clock.Now(), s.Location())
}

func putDay(t *testing.T, c *apitest.Client, d dates.Date, body any) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, dayPath(d), body)
}

func readDays(t *testing.T, c *apitest.Client, from, to dates.Date) []wire.MealPlanDay {
	t.Helper()
	q := fmt.Sprintf("%s?from=%s&to=%s", planPath, from, to)
	return apitest.Decode[wire.MealPlan](t, apitest.Do(t, c, http.MethodGet, q, nil)).Days
}

func i64(n int64) *int64   { return &n }
func str(s string) *string { return &s }
func num(n int) *int       { return &n }

func TestThePlanAnswersEveryDateInTheRange(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	today := todayOf(t, env)
	cases := []struct {
		name     string
		from, to string
		status   int
		days     int
	}{
		{"one day", today.String(), today.String(), http.StatusOK, 1},
		{"a week", today.String(), today.AddDays(6).String(), http.StatusOK, 7},
		{"the most", today.String(), today.AddDays(41).String(), http.StatusOK, 42},
		{"one too many", today.String(), today.AddDays(42).String(), http.StatusUnprocessableEntity, 0},
		{"backwards", today.AddDays(1).String(), today.String(), http.StatusUnprocessableEntity, 0},
		{"not a date", "soon", today.String(), http.StatusUnprocessableEntity, 0},
		{"no end", today.String(), "", http.StatusUnprocessableEntity, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := apitest.Do(t, wall, http.MethodGet, fmt.Sprintf("%s?from=%s&to=%s", planPath, c.from, c.to), nil)
			apitest.WantStatus(t, resp, c.status)
			if c.status != http.StatusOK {
				return
			}
			days := apitest.Decode[wire.MealPlan](t, resp).Days
			if len(days) != c.days {
				t.Fatalf("%d days, want %d", len(days), c.days)
			}
			for i, d := range days {
				want := today.AddDays(i).String()
				if d.Date != want || d.Planned || d.ToBuy.Count != 0 || d.Prep == nil || len(d.Prep) != 0 {
					t.Errorf("day %d = %+v, want unplanned %s with an empty prep list", i, d, want)
				}
			}
		})
	}
}

func TestADayIsPlannedWithARecipeOrATitle(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	today := todayOf(t, env)
	jo := env.Person(t, "Jo").ID
	recipe := upsert(t, env, stew(nil))
	if _, err := env.DB.SettingsGet(t.Context()); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		body   any
		status int
	}{
		{"with a recipe", wire.SetMealPlanDay{RecipeID: &recipe}, http.StatusOK},
		{"with a title", wire.SetMealPlanDay{Title: str("Pizza night")}, http.StatusOK},
		{"both", wire.SetMealPlanDay{RecipeID: &recipe, Title: str("Pizza")}, http.StatusUnprocessableEntity},
		{"neither", wire.SetMealPlanDay{Note: str("Hi")}, http.StatusUnprocessableEntity},
		{"a blank title", wire.SetMealPlanDay{Title: str("   ")}, http.StatusUnprocessableEntity},
		{"an unknown recipe", wire.SetMealPlanDay{RecipeID: i64(99999)}, http.StatusUnprocessableEntity},
		{"an unknown cook", wire.SetMealPlanDay{Title: str("Soup"), CookPersonID: i64(99999)}, http.StatusUnprocessableEntity},
		{"a bad time", wire.SetMealPlanDay{Title: str("Soup"), ServeTime: str("25:00")}, http.StatusUnprocessableEntity},
		{"no servings", wire.SetMealPlanDay{Title: str("Soup"), Servings: num(0)}, http.StatusUnprocessableEntity},
		{"all of it", wire.SetMealPlanDay{Title: str("Soup"), CookPersonID: &jo, ServeTime: str("17:45"), Servings: num(3), Note: str("Early")}, http.StatusOK},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			day := today.AddDays(i)
			apitest.WantStatus(t, putDay(t, parent, day, c.body), c.status)
			got := readDays(t, wall, day, day)[0]
			if c.status != http.StatusOK {
				if got.Planned {
					t.Errorf("a refused write planned the day: %+v", got)
				}
				return
			}
			if !got.Planned || got.Title == "" {
				t.Errorf("day = %+v, want planned with a title", got)
			}
		})
	}

	t.Run("a recipe's title is copied and it carries the recipe's numbers", func(t *testing.T) {
		d := today.AddDays(20)
		got := apitest.Decode[wire.MealPlanDay](t, putDay(t, parent, d, wire.SetMealPlanDay{RecipeID: &recipe}))
		if got.Title != "Beef stew" || got.RecipeID == nil || *got.RecipeID != recipe || got.Servings == nil || *got.Servings != 4 ||
			got.TotalMin == nil || *got.TotalMin != 135 {
			t.Errorf("day = %+v", got)
		}
	})
	t.Run("a title alone has no recipe, servings or total", func(t *testing.T) {
		d := today.AddDays(21)
		got := apitest.Decode[wire.MealPlanDay](t, putDay(t, parent, d, wire.SetMealPlanDay{Title: str("Leftovers")}))
		if got.RecipeID != nil || got.Servings != nil || got.TotalMin != nil || got.Title != "Leftovers" {
			t.Errorf("day = %+v", got)
		}
	})
}

func TestPlanningADayAgainReplacesIt(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	d := todayOf(t, env).AddDays(2)
	jo := env.Person(t, "Jo").ID
	putDay(t, parent, d, wire.SetMealPlanDay{Title: str("Soup"), CookPersonID: &jo, ServeTime: str("17:00"), Servings: num(6), Note: str("Early")})
	apitest.WantStatus(t, putDay(t, parent, d, wire.SetMealPlanDay{Title: str("Tacos")}), http.StatusOK)
	got := readDays(t, wall, d, d)[0]
	if got.Title != "Tacos" || got.CookPersonID != nil || got.Servings != nil || got.Note != "" || got.ServeTime == "17:00" {
		t.Errorf("replaced day = %+v, want only the new title", got)
	}
	if n := count(t, env, "meal_plan"); n != 1 {
		t.Errorf("%d rows, want 1", n)
	}
}

func TestADayIsClearedAndClearedAgain(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	d := todayOf(t, env)
	putDay(t, parent, d, wire.SetMealPlanDay{Title: str("Soup")})
	for range 2 {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, dayPath(d), nil), http.StatusNoContent)
		if got := readDays(t, wall, d, d)[0]; got.Planned {
			t.Fatalf("day = %+v, want cleared", got)
		}
	}
}

func TestADayFallsBackToTheRecipeAndTheHousehold(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	today := todayOf(t, env)
	fi, jo := env.Person(t, "Fi").ID, env.Person(t, "Jo").ID
	recipe := upsert(t, env, stew(nil))
	if err := store.Exec(t.Context(), env.DB, "usual cook", `UPDATE meal_recipes SET cook_person_id = $1`, fi); err != nil {
		t.Fatal(err)
	}
	settings, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name     string
		body     wire.SetMealPlanDay
		cook     int64
		serve    string
		servings int
	}{
		{"nothing set", wire.SetMealPlanDay{RecipeID: &recipe}, fi, settings.DinnerTime.String(), 4},
		{"all set", wire.SetMealPlanDay{RecipeID: &recipe, CookPersonID: &jo, ServeTime: str("19:15"), Servings: num(8)}, jo, "19:15", 8},
		{"only the cook", wire.SetMealPlanDay{RecipeID: &recipe, CookPersonID: &jo}, jo, settings.DinnerTime.String(), 4},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := today.AddDays(i)
			apitest.WantStatus(t, putDay(t, parent, d, c.body), http.StatusOK)
			got := readDays(t, wall, d, d)[0]
			if got.CookPersonID == nil || *got.CookPersonID != c.cook || got.ServeTime != c.serve || got.Servings == nil || *got.Servings != c.servings {
				t.Errorf("day = %+v, want cook %d at %s for %d", got, c.cook, c.serve, c.servings)
			}
		})
	}
}

func TestADayWhoseRecipeIsArchivedKeepsItsTitle(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	d := todayOf(t, env).AddDays(1)
	recipe := upsert(t, env, stew(nil))
	putDay(t, parent, d, wire.SetMealPlanDay{RecipeID: &recipe})

	// archived, then deleted outright: the answer stays whole both times.
	for _, step := range []struct{ name, sql string }{
		{"archived", `UPDATE meal_recipes SET archived_at = now()`},
		{"deleted", `DELETE FROM meal_recipes`},
	} {
		if err := store.Exec(t.Context(), env.DB, step.name, step.sql); err != nil {
			t.Fatal(err)
		}
		got := readDays(t, wall, d, d)[0]
		if !got.Planned || got.Title != "Beef stew" || got.RecipeID != nil || got.TotalMin != nil {
			t.Errorf("%s: day = %+v, want the title and no recipe", step.name, got)
		}
	}
}

func TestARenameReachesDaysFromTodayOn(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	wall := env.AsDevice(t)
	today := todayOf(t, env)
	recipe := upsert(t, env, stew(nil))
	for _, off := range []int{0, 3} {
		apitest.WantStatus(t, putDay(t, parent, today.AddDays(off), wire.SetMealPlanDay{RecipeID: &recipe}), http.StatusOK)
	}
	// A day already eaten, planned with the same recipe.
	if err := store.Exec(t.Context(), env.DB, "an old day", `
		INSERT INTO meal_plan (on_date, recipe_id, title, created_at, updated_at) VALUES ($1, $2, 'Beef stew', now(), now())`,
		today.AddDays(-5), recipe); err != nil {
		t.Fatal(err)
	}
	upsert(t, env, stew(func(r *meals.SourceRecipe) { r.Title = "Slow beef stew" }))

	days := readDays(t, wall, today.AddDays(-5), today.AddDays(3))
	got := map[int]string{}
	for i, d := range days {
		got[i-5] = d.Title
	}
	if got[-5] != "Beef stew" || got[0] != "Slow beef stew" || got[3] != "Slow beef stew" {
		t.Errorf("titles = %v, want the past day kept and today on renamed", got)
	}
}

func TestOnlyAParentPlansTheDinner(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	const pin = "73918264"
	alex := env.Person(t, "Alex")
	if err := env.Auth.SetPIN(t.Context(), alex.ID, pin); err != nil {
		t.Fatal(err)
	}
	d := todayOf(t, env).AddDays(1)
	body := wire.SetMealPlanDay{Title: str("Soup")}
	type call struct {
		name   string
		client *apitest.Client
		status int
		kind   string
	}
	calls := []call{
		{"a kid signed in", env.AsPerson(t, env.Person(t, "Fi").ID), http.StatusForbidden, "parent_needed"},
		{"the bare wall", env.AsDevice(t), http.StatusForbidden, "parent_needed"},
		{"a read token", env.AsService(t, "read"), http.StatusForbidden, ""},
		{"a wrong PIN", env.AsDevice(t).With("X-Parent-Pin", "64829137"), http.StatusUnauthorized, ""},
		{"a parent's PIN with no cookie", env.AsDevice(t).With("X-Parent-Pin", pin), http.StatusOK, ""},
		{"a parent signed in", env.AsParent(t), http.StatusOK, ""},
	}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			for _, req := range []struct {
				method string
				body   any
			}{{http.MethodPut, body}, {http.MethodDelete, nil}} {
				resp := apitest.Do(t, c.client, req.method, dayPath(d), req.body)
				want := c.status
				if want == http.StatusOK && req.method == http.MethodDelete {
					want = http.StatusNoContent
				}
				if resp.StatusCode != want {
					t.Fatalf("%s: status %d, want %d", req.method, resp.StatusCode, want)
				}
				if c.kind != "" {
					var p struct {
						Type string `json:"type"`
					}
					if p = apitest.Decode[struct {
						Type string `json:"type"`
					}](t, resp); p.Type != c.kind {
						t.Errorf("%s: type %q, want %q", req.method, p.Type, c.kind)
					}
				}
			}
		})
	}

	t.Run("a parent's PIN credits that parent", func(t *testing.T) {
		pinned := env.AsDevice(t).With("X-Parent-Pin", pin)
		apitest.WantStatus(t, putDay(t, pinned, d, body), http.StatusOK)
		by, err := store.QueryOne(t.Context(), env.DB, "set by", store.Value[*int64], `SELECT set_by_id FROM meal_plan WHERE on_date = $1`, d)
		if err != nil || by == nil || *by != alex.ID {
			t.Errorf("set_by_id = %v (%v), want %d", by, err, alex.ID)
		}
	})
}

func TestPlanDatesHaveLimits(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	today := todayOf(t, env)
	cases := []struct {
		name   string
		day    dates.Date
		status int
	}{
		{"a year ahead", today.AddDays(365), http.StatusOK},
		{"past a year", today.AddDays(366), http.StatusUnprocessableEntity},
		{"60 days back", today.AddDays(-60), http.StatusOK},
		{"61 days back", today.AddDays(-61), http.StatusUnprocessableEntity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, putDay(t, parent, c.day, wire.SetMealPlanDay{Title: str("Soup")}), c.status)
		})
	}
	apitest.WantStatus(t, putDay(t, parent, today, map[string]any{"title": "x", "servings": 500}), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, planPath+"/tomorrow", wire.SetMealPlanDay{Title: str("x")}), http.StatusUnprocessableEntity)
}

func TestPlanWritesTellMealsAndToday(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	published := env.Published(t)
	d := todayOf(t, env)
	putDay(t, parent, d, wire.SetMealPlanDay{Title: str("Soup")})
	apitest.Do(t, parent, http.MethodDelete, dayPath(d), nil)
	got := published()
	want := []string{"meals.plan.set: meals,today,todos,people", "meals.plan.cleared: meals,today,todos,people"}
	if !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
}

func TestTheDinnerSourceAnswersFromThePlan(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	today := todayOf(t, env)
	monday := today.Monday()
	recipe := upsert(t, env, stew(nil))
	putDay(t, parent, monday, wire.SetMealPlanDay{RecipeID: &recipe, ServeTime: str("18:30")})
	putDay(t, parent, monday.AddDays(2), wire.SetMealPlanDay{Title: str("Pizza night"), Note: str("Movie after")})

	got, err := env.Src.Dinners.Dinners(t.Context(), monday, monday.AddDays(3))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("%d dinners, want 4", len(got))
	}
	first, third := got[0], got[2]
	if !first.Planned || first.Title != "Beef stew" || first.RecipeID != recipe || first.MealID == 0 ||
		first.ServeTime.String() != "18:30" || first.DurationMin != 135 {
		t.Errorf("first = %+v", first)
	}
	if !third.Planned || third.Title != "Pizza night" || third.Note != "Movie after" || third.RecipeID != 0 || third.DurationMin != 0 {
		t.Errorf("third = %+v", third)
	}
	if got[1].Planned || got[3].Planned || got[1].Date != monday.AddDays(1) {
		t.Errorf("open days = %+v, %+v", got[1], got[3])
	}
	planned, total, err := env.Src.Dinners.PlannedNights(t.Context(), monday)
	if err != nil || planned != 2 || total != 7 {
		t.Errorf("PlannedNights = %d of %d (%v), want 2 of 7", planned, total, err)
	}
	if ahead, err := env.Src.Dinners.GetAhead(t.Context(), today); err != nil || ahead != nil {
		t.Errorf("GetAhead = %v (%v), want nothing", ahead, err)
	}
}

func TestAnUnenrolledScreenCannotReadThePlan(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	d := todayOf(t, env)
	resp := apitest.Do(t, env.Anonymous(), http.MethodGet, fmt.Sprintf("%s?from=%s&to=%s", planPath, d, d), nil)
	apitest.WantStatus(t, resp, http.StatusUnauthorized)
}

func TestARefusedWriteChangesNothing(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	d := todayOf(t, env)
	for _, c := range []*apitest.Client{env.AsDevice(t), env.AsPerson(t, env.Person(t, "Fi").ID)} {
		apitest.WantStatus(t, putDay(t, c, d, wire.SetMealPlanDay{Title: str("Soup")}), http.StatusForbidden)
		apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, dayPath(d), nil), http.StatusForbidden)
	}
	if n := count(t, env, "meal_plan"); n != 0 {
		t.Errorf("%d plan rows after refused writes, want 0", n)
	}
}

func TestAWrongPINOnAPlanWriteCountsTowardTheScreensCap(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	const pin = "73918264"
	if err := env.Auth.SetPIN(t.Context(), env.Person(t, "Alex").ID, pin); err != nil {
		t.Fatal(err)
	}
	d := todayOf(t, env)
	wall := env.AsDevice(t)
	for range 5 {
		apitest.WantStatus(t, putDay(t, wall.With("X-Parent-Pin", "64829137"), d, wire.SetMealPlanDay{Title: str("Soup")}), http.StatusUnauthorized)
	}
	// The screen is locked out: even the right PIN waits.
	apitest.WantStatus(t, putDay(t, wall.With("X-Parent-Pin", pin), d, wire.SetMealPlanDay{Title: str("Soup")}), http.StatusTooManyRequests)
	if n := count(t, env, "meal_plan"); n != 0 {
		t.Errorf("%d plan rows, want 0", n)
	}
}

func TestSettingServingsTouchesNothingElseOnTheDay(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	cook := w.fi
	day, empty := w.today.AddDays(2), w.today.AddDays(3)
	tooOld, tooFar := w.today.AddDays(-61), w.today.AddDays(366)
	// Days outside the window that do have a dinner, so a refusal is the date's
	// and not a missing day.
	for _, d := range []dates.Date{tooOld, tooFar} {
		exec(t, w.env, `INSERT INTO meal_plan (on_date, title, created_at, updated_at) VALUES ($1, 'Old', now(), now())`, d)
	}
	note, at, servings := "Use the big pot", "18:30", 4
	planned := apitest.Decode[wire.MealPlanDay](t, putDay(t, w.parent, day,
		wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &cook, ServeTime: &at, Servings: &servings, Note: &note}))
	if len(planned.Prep) == 0 {
		t.Fatal("the day has no prep steps to keep")
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(planned.Prep[0].ID), nil), http.StatusOK)
	before := readDays(t, w.parent, day, day)[0]

	servingsPath := func(d string) string { return planPath + "/" + d + "/servings" }
	ok := func(n int) any { return wire.SetMealPlanServings{Servings: n} }
	cases := []struct {
		name   string
		client *apitest.Client
		date   string
		body   any
		status int
	}{
		{"a parent sets it", w.parent, day.String(), ok(9), http.StatusOK},
		{"the lowest", w.parent, day.String(), ok(1), http.StatusOK},
		{"the highest", w.parent, day.String(), ok(200), http.StatusOK},
		{"zero", w.parent, day.String(), ok(0), http.StatusUnprocessableEntity},
		{"too many", w.parent, day.String(), ok(201), http.StatusUnprocessableEntity},
		{"no dinner that day", w.parent, empty.String(), ok(4), http.StatusNotFound},
		{"more than 60 days back", w.parent, tooOld.String(), ok(4), http.StatusUnprocessableEntity},
		{"more than a year ahead", w.parent, tooFar.String(), ok(4), http.StatusUnprocessableEntity},
		{"a date that is not a date", w.parent, "soon", ok(4), http.StatusUnprocessableEntity},
		{"a kid", w.kidFi, day.String(), ok(4), http.StatusForbidden},
		{"the bare wall", w.wall, day.String(), ok(4), http.StatusForbidden},
		{"a read token", w.env.AsService(t, "read"), day.String(), ok(4), http.StatusForbidden},
		{"a write token", w.env.AsService(t, "write"), day.String(), ok(4), http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := apitest.Do(t, c.client, http.MethodPut, servingsPath(c.date), c.body)
			apitest.WantStatus(t, resp, c.status)
			if c.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.MealPlanDay](t, resp)
			n := c.body.(wire.SetMealPlanServings).Servings
			if got.Servings == nil || *got.Servings != n {
				t.Fatalf("servings = %v, want %d", got.Servings, n)
			}
			if got.Note != note || got.ServeTime != at || got.Title != before.Title ||
				!slices.Equal(ids(got.RecipeID, got.CookPersonID), ids(before.RecipeID, before.CookPersonID)) {
				t.Errorf("the day changed: got %+v, before %+v", got, before)
			}
			if len(got.Prep) != len(before.Prep) {
				t.Fatalf("prep = %+v, before %+v", got.Prep, before.Prep)
			}
			for i := range got.Prep {
				if got.Prep[i].ID != before.Prep[i].ID || got.Prep[i].DoneAt != before.Prep[i].DoneAt {
					t.Errorf("prep step %d changed: %+v, before %+v", i, got.Prep[i], before.Prep[i])
				}
			}
		})
	}
	// A refused date left its own day alone.
	for _, d := range []dates.Date{tooOld, tooFar} {
		n, err := store.QueryOne(t.Context(), w.env.DB, "changed days", store.Value[int],
			`SELECT count(*) FROM meal_plan WHERE on_date = $1 AND (servings IS NOT NULL OR set_by_id IS NOT NULL)`, d)
		if err != nil || n != 0 {
			t.Errorf("%s: changed rows %d, err %v", d, n, err)
		}
	}
}

// ids reads two optional ids as plain numbers, 0 for none.
func ids(a, b *int64) []int64 {
	out := make([]int64, 0, 2)
	for _, p := range []*int64{a, b} {
		if p == nil {
			out = append(out, 0)
		} else {
			out = append(out, *p)
		}
	}
	return out
}

const copyPath = planPath + "/copy"

func copyBody(from, to dates.Date) wire.CopyMealPlanWeek {
	return wire.CopyMealPlanWeek{FromMonday: from.String(), ToMonday: to.String()}
}

func TestCopyingAWeekFillsOnlyTheEmptyDaysAndCopiesTheDaysOwnValues(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	from := w.today.Monday().AddDays(14)
	to := from.AddDays(7)
	cook, at, servings, note := w.fi, "18:30", 6, "Use the big pot"
	// Monday: a recipe with its own cook, time, servings and note, and a prep
	// step ticked. Wednesday: a title. Friday: a recipe that is then put away.
	friday := upsert(t, w.env, stew(func(r *meals.SourceRecipe) { r.SourceID, r.Title = "mealie-chili", "Chili" }))
	apitest.WantStatus(t, putDay(t, w.parent, from, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &cook, ServeTime: &at, Servings: &servings, Note: &note}), http.StatusOK)
	apitest.WantStatus(t, putDay(t, w.parent, from.AddDays(2), wire.SetMealPlanDay{Title: new("Pizza night")}), http.StatusOK)
	apitest.WantStatus(t, putDay(t, w.parent, from.AddDays(4), wire.SetMealPlanDay{RecipeID: &friday}), http.StatusOK)
	exec(t, w.env, `UPDATE meal_recipes SET archived_at = now() WHERE id = $1`, friday)
	step := readDays(t, w.parent, from, from)[0].Prep[0].ID
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, tickPath(step), nil), http.StatusOK)
	// The target week already has Wednesday planned: it is kept.
	apitest.WantStatus(t, putDay(t, w.parent, to.AddDays(2), wire.SetMealPlanDay{Title: new("Leftovers")}), http.StatusOK)
	groceries := func() int {
		n, err := store.QueryOne(t.Context(), w.env.DB, "groceries", store.Value[int], `SELECT count(*) FROM grocery_items`)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	groceriesBefore := groceries()
	published := w.env.Published(t)

	resp := apitest.Do(t, w.parent, http.MethodPost, copyPath, copyBody(from, to))
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.MealPlanCopy](t, resp)
	if want := []string{to.String(), to.AddDays(4).String()}; !slices.Equal(got.CopiedDays, want) {
		t.Fatalf("copiedDays = %v, want %v", got.CopiedDays, want)
	}
	if len(got.Days) != 7 || got.Days[0].Date != to.String() || got.Days[6].Date != to.AddDays(6).String() {
		t.Fatalf("days = %+v", got.Days)
	}
	mon, wed, fri, tue := got.Days[0], got.Days[2], got.Days[4], got.Days[1]
	if mon.RecipeID == nil || *mon.RecipeID != w.recipe || *mon.CookPersonID != cook || mon.ServeTime != at || *mon.Servings != servings || mon.Note != note {
		t.Errorf("Monday = %+v", mon)
	}
	if len(mon.Prep) == 0 {
		t.Fatal("Monday has no prep steps")
	}
	for _, s := range mon.Prep {
		if s.DoneAt != "" || s.PersonID != nil && *s.PersonID != cook {
			t.Errorf("a copied step is ticked or given: %+v", s)
		}
	}
	if wed.Title != "Leftovers" {
		t.Errorf("a planned target day was changed: %+v", wed)
	}
	if fri.RecipeID != nil || fri.Title == "" {
		t.Errorf("Friday should keep the title alone: %+v", fri)
	}
	if tue.Planned {
		t.Errorf("a source day with no dinner filled its target: %+v", tue)
	}
	if groceries() != groceriesBefore {
		t.Error("a copy wrote to the grocery list")
	}
	if want := "meals.plan.copied: meals,today,todos,people"; !slices.Contains(published(), want) {
		t.Errorf("told %v, want %q", published(), want)
	}
	// Copying again fills nothing and still answers.
	again := apitest.Decode[wire.MealPlanCopy](t, apitest.Do(t, w.parent, http.MethodPost, copyPath, copyBody(from, to)))
	if again.CopiedDays == nil || len(again.CopiedDays) != 0 || len(again.Days) != 7 {
		t.Errorf("a second copy = %+v", again)
	}
}

func TestCopyingAWeekIsRefusedFor(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	from := w.today.Monday().AddDays(14)
	apitest.WantStatus(t, putDay(t, w.parent, from, wire.SetMealPlanDay{Title: new("Soup")}), http.StatusOK)
	cases := []struct {
		name   string
		client *apitest.Client
		body   any
		status int
	}{
		{"a source week with no dinners", w.parent, copyBody(from.AddDays(7), from.AddDays(14)), http.StatusUnprocessableEntity},
		{"a source day that is not a Monday", w.parent, copyBody(from.AddDays(1), from.AddDays(7)), http.StatusUnprocessableEntity},
		{"a target day that is not a Monday", w.parent, copyBody(from, from.AddDays(8)), http.StatusUnprocessableEntity},
		{"the same week", w.parent, copyBody(from, from), http.StatusUnprocessableEntity},
		{"a target week more than a year ahead", w.parent, copyBody(from, w.today.Monday().AddDays(7*53)), http.StatusUnprocessableEntity},
		{"a target week too far back", w.parent, copyBody(from, w.today.Monday().AddDays(-7*10)), http.StatusUnprocessableEntity},
		{"a date that is not a date", w.parent, wire.CopyMealPlanWeek{FromMonday: "soon", ToMonday: from.String()}, http.StatusUnprocessableEntity},
		{"a kid", w.kidFi, copyBody(from, from.AddDays(7)), http.StatusForbidden},
		{"the bare wall", w.wall, copyBody(from, from.AddDays(7)), http.StatusForbidden},
		{"a read token", w.env.AsService(t, "read"), copyBody(from, from.AddDays(7)), http.StatusForbidden},
		{"a write token", w.env.AsService(t, "write"), copyBody(from, from.AddDays(7)), http.StatusForbidden},
		{"a parent, which works", w.parent, copyBody(from, from.AddDays(7)), http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, c.client, http.MethodPost, copyPath, c.body), c.status)
		})
	}
}
