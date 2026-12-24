package meals_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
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
	cases := []struct {
		name   string
		client *apitest.Client
		status int
	}{
		{"parent", env.AsParent(t), 200},
		{"a bare wall", env.AsDevice(t), 403},
		{"a kid", env.AsPerson(t, env.Person(t, "Fi").ID), 403},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := apitest.Do(t, tc.client, http.MethodPut, oursPath(id), body).StatusCode; got != tc.status {
				t.Errorf("status = %d, want %d", got, tc.status)
			}
		})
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
