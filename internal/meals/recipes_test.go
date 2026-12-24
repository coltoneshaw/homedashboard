package meals_test

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const recipesPath = "/api/v1/meals/recipes"

func qty(s string) *quantity.Quantity {
	q, err := quantity.Parse(s)
	if err != nil {
		panic(err)
	}
	return &q
}

func recipePath(id int64) string { return fmt.Sprintf("%s/%d", recipesPath, id) }

// stew is a recipe from the source that is valid until a row changes it.
func stew(change func(*meals.SourceRecipe)) *meals.SourceRecipe {
	in := &meals.SourceRecipe{
		SourceID: "mealie-stew", Title: "Beef stew", Description: "A slow one.", Servings: kit.Ptr(4), PrepMin: 15, CookMin: 120,
		Note: "Better the next day.", URL: "https://mealie.example/r/stew",
		Ingredients: []meals.SourceIngredient{
			{Name: "Beef", Text: "2 lb beef", Quantity: qty("2"), Unit: "lb"},
			{Name: "Carrots", Quantity: qty("1.5"), Unit: "lb"},
			{Name: "A good pinch of salt", Text: "A good pinch of salt"},
		},
		Steps: []meals.SourceStep{
			{Text: "Brown the beef.", Uses: []int{0}},
			{Text: "Add the carrots and salt and simmer.", Uses: []int{1, 2}},
			{Text: "Rest for ten minutes."},
		},
	}
	if change != nil {
		change(in)
	}
	return in
}

func upsert(t *testing.T, env *apitest.Env, in *meals.SourceRecipe) int64 {
	t.Helper()
	id, err := meals.Upsert(t.Context(), env.DB, in)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func read(t *testing.T, env *apitest.Env, id int64, query string) wire.MealRecipe {
	t.Helper()
	return apitest.Decode[wire.MealRecipe](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, recipePath(id)+query, nil))
}

func count(t *testing.T, env *apitest.Env, table string) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), env.DB, "count "+table, store.Value[int], `SELECT count(*) FROM `+table)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestARecipeIsReadBackWithWhatItUses(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi").ID
	id := upsert(t, env, stew(nil))
	if err := store.Exec(t.Context(), env.DB, "set the cook", `UPDATE meal_recipes SET cook_person_id = $1`, fi); err != nil {
		t.Fatal(err)
	}

	got := read(t, env, id, "")
	if got.Title != "Beef stew" || got.Description != "A slow one." || got.Note != "Better the next day." ||
		got.SourceURL == "" || got.Servings == nil || *got.Servings != 4 || got.BaseServings == nil || *got.BaseServings != 4 || got.PrepMin != 15 || got.CookMin != 120 {
		t.Fatalf("recipe = %+v", got)
	}
	if got.CookPersonID == nil || *got.CookPersonID != fi {
		t.Errorf("cook = %v, want %d", got.CookPersonID, fi)
	}
	names := make([]string, 0, len(got.Ingredients))
	for _, i := range got.Ingredients {
		names = append(names, i.Name)
	}
	if !slices.Equal(names, []string{"Beef", "Carrots", "A good pinch of salt"}) {
		t.Errorf("ingredients %v, in the order given", names)
	}
	if got.Ingredients[0].Text != "2 lb beef" || got.Ingredients[2].Quantity != nil {
		t.Errorf("ingredients = %+v", got.Ingredients)
	}
	if !slices.Equal(got.Steps[0].Uses, []int64{got.Ingredients[0].ID}) ||
		!slices.Equal(got.Steps[1].Uses, []int64{got.Ingredients[1].ID, got.Ingredients[2].ID}) ||
		got.Steps[2].Uses == nil || len(got.Steps[2].Uses) != 0 {
		t.Errorf("steps use %+v", got.Steps)
	}

	list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, recipesPath, nil))
	if len(list.Recipes) != 1 || list.Recipes[0].ID != id || list.Recipes[0].Description != "A slow one." {
		t.Fatalf("list = %+v", list)
	}
}

func TestServingsScaleOnlyWhatHasAQuantity(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(func(in *meals.SourceRecipe) {
		in.Ingredients = []meals.SourceIngredient{
			{Name: "Beef", Quantity: qty("2")},
			{Name: "Carrots", Quantity: qty("1.5")},
			{Name: "Thyme", Quantity: qty("0.333")},
			{Name: "salt to taste", Text: "salt to taste"},
		}
		in.Steps = nil
	}))
	wall := env.AsDevice(t)
	tests := []struct {
		name     string
		query    string
		servings int
		want     []string // by ingredient; "" is none
		status   int
	}{
		{"as written", "", 4, []string{"2", "1.5", "0.333", ""}, http.StatusOK},
		{"the same asked", "?servings=4", 4, []string{"2", "1.5", "0.333", ""}, http.StatusOK},
		{"doubled", "?servings=8", 8, []string{"4", "3", "0.666", ""}, http.StatusOK},
		{"halved", "?servings=2", 2, []string{"1", "0.75", "0.167", ""}, http.StatusOK},
		{"for one", "?servings=1", 1, []string{"0.5", "0.375", "0.083", ""}, http.StatusOK},
		{"for a crowd", "?servings=200", 200, []string{"100", "75", "16.65", ""}, http.StatusOK},
		{"none", "?servings=0", 0, nil, http.StatusUnprocessableEntity},
		{"too many", "?servings=201", 0, nil, http.StatusUnprocessableEntity},
		{"not a number", "?servings=lots", 0, nil, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := apitest.Do(t, wall, http.MethodGet, recipePath(id)+tt.query, nil)
			apitest.WantStatus(t, resp, tt.status)
			if tt.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.MealRecipe](t, resp)
			if !servesAs(got.Servings, tt.servings) || !servesAs(got.BaseServings, 4) {
				t.Errorf("servings %v of %v, want %d of 4", got.Servings, got.BaseServings, tt.servings)
			}
			for i, w := range tt.want {
				q := got.Ingredients[i].Quantity
				switch {
				case w == "" && q != nil:
					t.Errorf("%s has %q, want none", got.Ingredients[i].Name, *q)
				case w != "" && (q == nil || *q != w):
					t.Errorf("%s = %v, want %s", got.Ingredients[i].Name, q, w)
				}
			}
		})
	}
}

func TestUpsertReplacesWhatTheSourceOwnsAndKeepsOurs(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi").ID
	first := upsert(t, env, stew(nil))
	for _, sql := range []string{
		fmt.Sprintf(`UPDATE meal_recipes SET cook_person_id = %d`, fi),
		`INSERT INTO meal_prep_templates (recipe_id, text, days_before, at_time) SELECT id, 'Thaw the beef', 1, '09:00' FROM meal_recipes`,
	} {
		if err := store.Exec(t.Context(), env.DB, "ours", sql); err != nil {
			t.Fatal(err)
		}
	}

	later := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	second := upsert(t, env, stew(func(in *meals.SourceRecipe) {
		in.Title, in.Description, in.Servings, in.UpdatedAt = "Lentil soup", "", kit.Ptr(6), &later
		in.Ingredients = []meals.SourceIngredient{{Name: "Lentils", Quantity: qty("2"), Unit: "cup"}}
		in.Steps = []meals.SourceStep{{Text: "Simmer.", Uses: []int{0}}}
	}))
	if second != first {
		t.Fatalf("a known recipe got id %d, want %d", second, first)
	}
	got := read(t, env, first, "")
	if got.Title != "Lentil soup" || got.Servings == nil || *got.Servings != 6 || got.Description != "" || len(got.Ingredients) != 1 || len(got.Steps) != 1 {
		t.Fatalf("replaced = %+v", got)
	}
	if !slices.Equal(got.Steps[0].Uses, []int64{got.Ingredients[0].ID}) {
		t.Errorf("step uses %v, want the new lentils %d", got.Steps[0].Uses, got.Ingredients[0].ID)
	}
	if got.CookPersonID == nil || *got.CookPersonID != fi {
		t.Errorf("the cook did not survive: %v", got.CookPersonID)
	}
	if len(got.Prep) != 1 || got.Prep[0].Text != "Thaw the beef" || got.Prep[0].DaysBefore != 1 || got.Prep[0].AtTime == nil || *got.Prep[0].AtTime != "09:00" {
		t.Errorf("the prep did not survive: %+v", got.Prep)
	}
	for table, want := range map[string]int{
		"meal_recipes": 1, "meal_recipe_ingredients": 1, "meal_recipe_steps": 1, "meal_recipe_step_ingredients": 1, "meal_prep_templates": 1,
	} {
		if n := count(t, env, table); n != want {
			t.Errorf("%s has %d rows, want %d", table, n, want)
		}
	}
	// A different source id is a different recipe.
	other := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "mealie-other" }))
	if other == first || count(t, env, "meal_recipes") != 2 {
		t.Errorf("other = %d, recipes = %d", other, count(t, env, "meal_recipes"))
	}
}

func TestUpsertRefusesWhatTheTablesWouldNotHold(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	many := func(n int) []meals.SourceIngredient {
		out := make([]meals.SourceIngredient, n)
		for i := range out {
			out[i] = meals.SourceIngredient{Name: "Thing"}
		}
		return out
	}
	tests := []struct {
		name   string
		change func(*meals.SourceRecipe)
		ok     bool
	}{
		{"60 ingredients", func(in *meals.SourceRecipe) { in.Ingredients, in.Steps = many(60), nil }, true},
		{"61 ingredients", func(in *meals.SourceRecipe) { in.Ingredients, in.Steps = many(61), nil }, false},
		{"40 steps", func(in *meals.SourceRecipe) { in.Steps = make([]meals.SourceStep, 40); fill(in.Steps) }, true},
		{"41 steps", func(in *meals.SourceRecipe) { in.Steps = make([]meals.SourceStep, 41); fill(in.Steps) }, false},
		{"no source id", func(in *meals.SourceRecipe) { in.SourceID = "" }, false},
		{"no title", func(in *meals.SourceRecipe) { in.Title = "  " }, false},
		{"a title over 120", func(in *meals.SourceRecipe) { in.Title = strings.Repeat("x", 121) }, false},
		{"no servings", func(in *meals.SourceRecipe) { in.Servings = kit.Ptr(0) }, false},
		{"negative minutes", func(in *meals.SourceRecipe) { in.CookMin = -1 }, false},
		{"a link that is not one", func(in *meals.SourceRecipe) { in.URL = "javascript:alert(1)" }, false},
		{"an ingredient with no words at all", func(in *meals.SourceRecipe) { in.Ingredients[0] = meals.SourceIngredient{} }, false},
		{"an ingredient with only its line", func(in *meals.SourceRecipe) { in.Ingredients[0] = meals.SourceIngredient{Text: "a handful of herbs"} }, true},
		{"an amount of zero", func(in *meals.SourceRecipe) { in.Ingredients[0].Quantity = qty("0") }, false},
		{"a step using an ingredient that is not there", func(in *meals.SourceRecipe) { in.Steps[0].Uses = []int{9} }, false},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := stew(tt.change)
			if in.SourceID != "" {
				in.SourceID = fmt.Sprintf("case-%d", i)
			}
			_, err := meals.Upsert(t.Context(), env.DB, in)
			if tt.ok != (err == nil) || !tt.ok && !errors.Is(err, meals.ErrTooBig) {
				t.Fatalf("err = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}

func fill(steps []meals.SourceStep) {
	for i := range steps {
		steps[i].Text = "Do it."
	}
}

func TestUpsertKeepsNoMoreThanFiveHundredRecipes(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if err := store.Exec(t.Context(), env.DB, "fill recipes", `
		INSERT INTO meal_recipes (title, servings, created_at, updated_at)
		SELECT 'Recipe ' || n, 4, now(), now() FROM generate_series(1, 499) n`); err != nil {
		t.Fatal(err)
	}
	upsert(t, env, stew(nil))
	_, err := meals.Upsert(t.Context(), env.DB, stew(func(in *meals.SourceRecipe) { in.SourceID = "one-more" }))
	if !errors.Is(err, meals.ErrTooBig) {
		t.Fatalf("the 501st: %v", err)
	}
	// One already there can still be updated at the cap.
	upsert(t, env, stew(func(in *meals.SourceRecipe) { in.Title = "Changed" }))
}

func TestAnArchivedRecipeComingBackCountsAgainstTheCap(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	gone := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "old-pie"; in.Title = "Old pie" }))
	if err := meals.ArchiveSource(t.Context(), env.DB, "old-pie"); err != nil {
		t.Fatal(err)
	}
	if err := store.Exec(t.Context(), env.DB, "fill recipes", `
		INSERT INTO meal_recipes (title, servings, created_at, updated_at)
		SELECT 'Recipe ' || n, 4, now(), now() FROM generate_series(1, 500) n`); err != nil {
		t.Fatal(err)
	}
	_, err := meals.Upsert(t.Context(), env.DB, stew(func(in *meals.SourceRecipe) { in.SourceID = "old-pie"; in.Title = "Old pie" }))
	if !errors.Is(err, meals.ErrTooBig) {
		t.Fatalf("bringing it back at the cap: %v", err)
	}
	if err := store.Exec(t.Context(), env.DB, "make room", `DELETE FROM meal_recipes WHERE title = 'Recipe 1'`); err != nil {
		t.Fatal(err)
	}
	if back := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "old-pie"; in.Title = "Old pie" })); back != gone {
		t.Errorf("came back as %d, want %d", back, gone)
	}
}

func TestTwoUpsertsOfOneNewRecipeAtOnceLeaveOneRow(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	const racers = 8
	errs := make(chan error, racers)
	for range racers {
		go func() {
			_, err := meals.Upsert(t.Context(), env.DB, stew(nil))
			errs <- err
		}()
	}
	for range racers {
		if err := <-errs; err != nil {
			t.Errorf("upsert: %v", err)
		}
	}
	if n := count(t, env, "meal_recipes"); n != 1 {
		t.Errorf("rows = %d, want 1", n)
	}
}

func TestArchivingARecipeTheSourceDropped(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	keep := upsert(t, env, stew(nil))
	gone := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "old-pie"; in.Title = "Old pie" }))

	if err := meals.ArchiveSource(t.Context(), env.DB, "old-pie"); err != nil {
		t.Fatal(err)
	}
	if err := meals.ArchiveSource(t.Context(), env.DB, "old-pie"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("archiving twice: %v", err)
	}
	if err := meals.ArchiveSource(t.Context(), env.DB, "never-was"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("archiving an unknown one: %v", err)
	}
	wall := env.AsDevice(t)
	list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, wall, http.MethodGet, recipesPath, nil))
	if len(list.Recipes) != 1 || list.Recipes[0].ID != keep {
		t.Errorf("list = %+v, want only the kept recipe", list)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, recipePath(gone), nil), http.StatusNotFound)
	if n := count(t, env, "meal_recipes"); n != 2 {
		t.Errorf("rows = %d, the archived one is kept", n)
	}
	// The source bringing it back puts it on the list again.
	back := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "old-pie"; in.Title = "Old pie" }))
	if back != gone {
		t.Errorf("came back as %d, want %d", back, gone)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, recipePath(gone), nil), http.StatusOK)
}

func TestNothingWritesARecipeThroughTheAPI(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(nil))
	parent := env.AsParent(t)
	for _, tt := range []struct{ method, path string }{
		{http.MethodPost, recipesPath}, {http.MethodPut, recipePath(id)}, {http.MethodDelete, recipePath(id)},
	} {
		t.Run(tt.method, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, parent, tt.method, tt.path, map[string]any{"title": "x"}), http.StatusMethodNotAllowed)
		})
	}
	if n := count(t, env, "meal_recipes"); n != 1 {
		t.Errorf("rows = %d", n)
	}
}

func TestTheSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	r := upsert(t, env, stew(nil))
	other := upsert(t, env, stew(func(in *meals.SourceRecipe) { in.SourceID = "other" }))
	tests := []struct{ name, sql string }{
		{"no servings", `INSERT INTO meal_recipes (title, servings, created_at, updated_at) VALUES ('x', 0, now(), now())`},
		{"an empty title", `INSERT INTO meal_recipes (title, servings, created_at, updated_at) VALUES ('', 1, now(), now())`},
		{"negative minutes", `INSERT INTO meal_recipes (title, servings, prep_min, created_at, updated_at) VALUES ('x', 1, -1, now(), now())`},
		{"a source id twice", `INSERT INTO meal_recipes (title, servings, source_id, created_at, updated_at) VALUES ('x', 1, 'other', now(), now())`},
		{"an ingredient with no words", fmt.Sprintf(`INSERT INTO meal_recipe_ingredients (recipe_id) VALUES (%d)`, r)},
		{"a zero quantity", fmt.Sprintf(`INSERT INTO meal_recipe_ingredients (recipe_id, name, quantity_milli) VALUES (%d, 'x', 0)`, r)},
		{"prep a day before minus one", fmt.Sprintf(`INSERT INTO meal_prep_templates (recipe_id, text, days_before) VALUES (%d, 'x', -1)`, r)},
		{"a step using another recipe's ingredient", fmt.Sprintf(`
			INSERT INTO meal_recipe_step_ingredients (step_id, ingredient_id, recipe_id)
			SELECT s.id, i.id, s.recipe_id FROM meal_recipe_steps s, meal_recipe_ingredients i
			WHERE s.recipe_id = %d AND i.recipe_id = %d LIMIT 1`, r, other)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := store.Exec(t.Context(), env.DB, tt.name, tt.sql); err == nil {
				t.Fatal("the schema took it")
			}
		})
	}
	// An ingredient with only its line is fine.
	if err := store.Exec(t.Context(), env.DB, "line only", fmt.Sprintf(`INSERT INTO meal_recipe_ingredients (recipe_id, original_text) VALUES (%d, 'a handful')`, r)); err != nil {
		t.Errorf("a line with no name: %v", err)
	}
}

func TestADeletedCookLeavesTheRecipe(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi").ID
	id := upsert(t, env, stew(nil))
	if err := store.Exec(t.Context(), env.DB, "set the cook", `UPDATE meal_recipes SET cook_person_id = $1`, fi); err != nil {
		t.Fatal(err)
	}
	if err := store.Exec(t.Context(), env.DB, "delete the cook", `DELETE FROM people WHERE id = $1`, fi); err != nil {
		t.Fatal(err)
	}
	if got := read(t, env, id, ""); got.CookPersonID != nil {
		t.Errorf("cook = %d, want none", *got.CookPersonID)
	}
}

// A recipe that does not say how many it serves says so: servings is left out
// on the wire, and asking for some changes no amount.
func TestARecipeWithNoServingsLeavesThemOut(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(func(in *meals.SourceRecipe) {
		in.Servings = nil
		in.Ingredients = []meals.SourceIngredient{{Name: "Beef", Quantity: qty("2")}}
		in.Steps = nil
	}))
	wall := env.AsDevice(t)
	for _, query := range []string{"", "?servings=8"} {
		t.Run("read"+query, func(t *testing.T) {
			resp := apitest.Do(t, wall, http.MethodGet, recipePath(id)+query, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.MealRecipe](t, resp)
			if got.Servings != nil || got.BaseServings != nil || got.Ingredients[0].Quantity == nil || *got.Ingredients[0].Quantity != "2" {
				t.Errorf("servings %v of %v, beef %v; want none and 2 as written", got.Servings, got.BaseServings, got.Ingredients[0].Quantity)
			}
		})
	}
	list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/meals/recipes", nil))
	if len(list.Recipes) != 1 || list.Recipes[0].Servings != nil {
		t.Errorf("list = %+v, want no servings", list.Recipes)
	}
}
