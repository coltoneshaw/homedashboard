package meals_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func oursPath(id int64) string { return recipePath(id) + "/ours" }

func TestOursIsReplacedWholeAndRefused(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(nil))
	fi := env.Person(t, "Fi")
	wren := env.Person(t, "Wren")
	if err := store.Exec(t.Context(), env.DB, "away", `UPDATE people SET active = false WHERE id = $1`, wren.ID); err != nil {
		t.Fatal(err)
	}
	gone := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "old" }))
	if err := meals.ArchiveSource(t.Context(), env.DB, "old"); err != nil {
		t.Fatal(err)
	}
	parent := env.AsParent(t)
	step := func(text string, days int, at *string) wire.MealPrepStepIn {
		return wire.MealPrepStepIn{Text: text, DaysBefore: days, AtTime: at}
	}
	many := make([]wire.MealPrepStepIn, 0, 11)
	for range 11 {
		many = append(many, step("x", 0, nil))
	}
	cases := []struct {
		name   string
		id     int64
		body   wire.SetMealRecipeOurs
		status int
		cook   *int64
		prep   []string
	}{
		{"cook and two steps", id, wire.SetMealRecipeOurs{CookPersonID: &fi.ID, Prep: []wire.MealPrepStepIn{step("Thaw the beef", 1, str("09:00")), step("  Chop\u202e\x00 onions ", 0, nil)}}, 200, &fi.ID, []string{"Thaw the beef", "Chop onions"}},
		{"left out clears all", id, wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{}}, 200, nil, []string{}},
		{"unknown cook", id, wire.SetMealRecipeOurs{CookPersonID: i64(9999), Prep: []wire.MealPrepStepIn{}}, 422, nil, nil},
		{"inactive cook", id, wire.SetMealRecipeOurs{CookPersonID: &wren.ID, Prep: []wire.MealPrepStepIn{}}, 422, nil, nil},
		{"words that are only hidden", id, wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{step("\u200b\u202e", 0, nil)}}, 422, nil, nil},
		{"too many steps", id, wire.SetMealRecipeOurs{Prep: many}, 422, nil, nil},
		{"too long ahead", id, wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{step("x", 15, nil)}}, 422, nil, nil},
		{"bad time", id, wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{step("x", 1, str("25:00"))}}, 422, nil, nil},
		{"unknown recipe", 9999, wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{}}, 404, nil, nil},
		{"archived recipe", gone, wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{}}, 404, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPut, oursPath(tc.id), tc.body)
			if resp.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.status)
			}
			if tc.status != 200 {
				return
			}
			got := apitest.Decode[wire.MealRecipe](t, resp)
			var texts []string
			for _, p := range got.Prep {
				texts = append(texts, p.Text)
			}
			if texts == nil {
				texts = []string{}
			}
			if !slices.Equal(texts, tc.prep) || (got.CookPersonID == nil) != (tc.cook == nil) || (tc.cook != nil && *got.CookPersonID != *tc.cook) {
				t.Errorf("answer = cook %v prep %v", got.CookPersonID, texts)
			}
			if len(got.Prep) > 0 && (got.Prep[0].DaysBefore != 1 || got.Prep[0].AtTime == nil || *got.Prep[0].AtTime != "09:00") {
				t.Errorf("first step = %+v", got.Prep[0])
			}
		})
	}
}

func TestOursIsAParentsWrite(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(nil))
	body := wire.SetMealRecipeOurs{Prep: []wire.MealPrepStepIn{}}
	fi := env.Person(t, "Fi")
	// A parent signs in on a wall and locks it; the returned client is the
	// bare wall, locked.
	lockedWall := func() *apitest.Client {
		wall := env.AsDevice(t)
		token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, env.Person(t, "Alex").ID)
		if err != nil {
			t.Fatal(err)
		}
		by := wall.With("X-Signed-In", "yes")
		by.SetCookie(auth.PinCookieName, token)
		apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
		return wall
	}
	cases := []struct {
		name   string
		client func() *apitest.Client
		status int
		// problem is the answer's type when it is a refusal that can be stepped up.
		problem string
	}{
		{"a parent", func() *apitest.Client { return env.AsParent(t) }, 200, ""},
		{"a bare wall", func() *apitest.Client { return env.AsDevice(t) }, 403, "parent_needed"},
		{"a kid", func() *apitest.Client { return env.AsPerson(t, fi.ID) }, 403, "parent_needed"},
		{"a read token", func() *apitest.Client { return env.AsService(t, "read") }, 403, ""},
		{"a write token", func() *apitest.Client { return env.AsService(t, "write") }, 403, ""},
		{"an admin token", func() *apitest.Client { return env.AsService(t, "admin") }, 200, ""},
		{"a kid-locked screen", lockedWall, 403, "parent_needed"},
		{"a kid-locked screen with a parent's PIN", func() *apitest.Client {
			env.AsParentWithPIN(t)
			return lockedWall().With(auth.ParentPINHeader, apitest.ParentPIN)
		}, 200, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, tc.client(), http.MethodPut, oursPath(id), body)
			if resp.StatusCode != tc.status {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.status)
			}
			if tc.problem == "" || resp.StatusCode == http.StatusOK {
				return
			}
			if got := apitest.Decode[map[string]any](t, resp)["type"]; got != tc.problem {
				t.Errorf("problem type = %v, want %s", got, tc.problem)
			}
		})
	}
}

func TestRemovingTheCookLeavesTheRecipeWithNone(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(nil))
	fi := env.Person(t, "Fi")
	body := wire.SetMealRecipeOurs{CookPersonID: &fi.ID, Prep: []wire.MealPrepStepIn{{Text: "Thaw", DaysBefore: 1}}}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, oursPath(id), body), http.StatusOK)
	if err := store.Exec(t.Context(), env.DB, "remove person", `DELETE FROM people WHERE id = $1`, fi.ID); err != nil {
		t.Fatal(err)
	}
	got := read(t, env, id, "")
	if got.CookPersonID != nil || len(got.Prep) != 1 {
		t.Errorf("after the cook was removed: cook %v prep %+v", got.CookPersonID, got.Prep)
	}
}

func TestAnInactiveCookIsNotNamed(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(nil))
	fi := env.Person(t, "Fi")
	body := wire.SetMealRecipeOurs{CookPersonID: &fi.ID, Prep: []wire.MealPrepStepIn{}}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, oursPath(id), body), http.StatusOK)
	if err := store.Exec(t.Context(), env.DB, "away", `UPDATE people SET active = false WHERE id = $1`, fi.ID); err != nil {
		t.Fatal(err)
	}
	if got := read(t, env, id, ""); got.CookPersonID != nil {
		t.Errorf("the recipe names an inactive cook: %d", *got.CookPersonID)
	}
}

func TestOursSurvivesASyncAndAnArchive(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi")
	id := upsert(t, env, stew(nil))
	body := wire.SetMealRecipeOurs{CookPersonID: &fi.ID, Prep: []wire.MealPrepStepIn{{Text: "Thaw the beef", DaysBefore: 1}, {Text: "Soak beans", DaysBefore: 2, AtTime: str("20:00")}}}
	if got := apitest.Do(t, env.AsParent(t), http.MethodPut, oursPath(id), body).StatusCode; got != 200 {
		t.Fatalf("status = %d", got)
	}
	before := read(t, env, id, "")
	check := func(when string) {
		t.Helper()
		for who, c := range map[string]*apitest.Client{"kid": env.AsPerson(t, fi.ID), "wall": env.AsDevice(t)} {
			got := apitest.Decode[wire.MealRecipe](t, apitest.Do(t, c, http.MethodGet, recipePath(id), nil))
			if got.CookPersonID == nil || *got.CookPersonID != fi.ID || len(got.Prep) != 2 || got.Prep[1].Text != "Soak beans" || *got.Prep[1].AtTime != "20:00" {
				t.Errorf("%s: a %s reads cook %v prep %+v", when, who, got.CookPersonID, got.Prep)
			}
		}
	}
	check("written")
	upsert(t, env, stew(func(in *meals.SourceRecipe) {
		in.Title = "Lentil soup"
		in.Ingredients = []meals.SourceIngredient{{Name: "Lentils"}}
		in.Steps = []meals.SourceStep{{Text: "Simmer.", Uses: []int{0}}}
	}))
	after := read(t, env, id, "")
	if after.Ingredients[0].ID == before.Ingredients[0].ID || after.Steps[0].ID == before.Steps[0].ID {
		t.Fatal("the sync did not give new ingredient and step ids")
	}
	check("after a sync")
	if err := meals.ArchiveSource(t.Context(), env.DB, "mealie-stew"); err != nil {
		t.Fatal(err)
	}
	upsert(t, env, stew(nil))
	check("after archive and back")
}

func TestThePlansCookFallbackSkipsAnInactiveRecipeCook(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	parent := env.AsParent(t)
	id := upsert(t, env, stew(nil))
	fi := env.Person(t, "Fi")
	body := wire.SetMealRecipeOurs{CookPersonID: &fi.ID, Prep: []wire.MealPrepStepIn{}}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, oursPath(id), body), http.StatusOK)
	day := todayOf(t, env).Monday()
	apitest.WantStatus(t, putDay(t, parent, day, wire.SetMealPlanDay{RecipeID: &id}), http.StatusOK)
	setActive := func(active bool) {
		t.Helper()
		if err := store.Exec(t.Context(), env.DB, "set active", `UPDATE people SET active = $2 WHERE id = $1`, fi.ID, active); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name   string
		active bool
		want   int64
	}{
		{"an active recipe cook is the day's cook", true, fi.ID},
		{"an inactive recipe cook is named by no one", false, 0},
		{"made active again, the cook shows", true, fi.ID},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setActive(tc.active)
			days := readDays(t, parent, day, day)
			var plan int64
			if days[0].CookPersonID != nil {
				plan = *days[0].CookPersonID
			}
			if plan != tc.want {
				t.Errorf("GET /meals/plan cook = %d, want %d", plan, tc.want)
			}
			dinners, err := env.Src.Dinners.Dinners(t.Context(), day, day)
			if err != nil {
				t.Fatal(err)
			}
			if dinners[0].CookPersonID != tc.want {
				t.Errorf("Dinners cook = %d, want %d", dinners[0].CookPersonID, tc.want)
			}
		})
	}
}
