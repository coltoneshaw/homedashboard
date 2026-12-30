package meals_test

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const fromRecipePath = groceriesPath + "/from-recipe"

func fromRecipe(t *testing.T, c *apitest.Client, body any) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, fromRecipePath, body)
}

func TestAddingARecipeToTheList(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	id := upsert(t, env, stew(nil))
	got := apitest.Decode[wire.MealRecipeAdded](t, func() *http.Response {
		r := fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id, Date: kit.Ptr("2027-01-05")})
		apitest.WantStatus(t, r, http.StatusOK)
		return r
	}())
	if len(got.Items) != 3 || len(got.Unscaled) != 0 {
		t.Fatalf("answer = %+v, want 3 items and none unscaled", got)
	}
	want := []struct{ name, qty, unit string }{{"Beef", "2", "lb"}, {"Carrots", "1.5", "lb"}, {"A good pinch of salt", "", ""}}
	for i, w := range want {
		it := got.Items[i]
		q := ""
		if it.Quantity != nil {
			q = *it.Quantity
		}
		if it.Name != w.name || q != w.qty || it.Unit != w.unit {
			t.Errorf("item %d = %+v, want %v", i, it, w)
		}
		if it.RecipeID == nil || *it.RecipeID != id || it.ForDate == nil || *it.ForDate != "2027-01-05" {
			t.Errorf("item %d recipe or day = %v %v", i, it.RecipeID, it.ForDate)
		}
	}
	if n := len(groceryList(t, wall)); n != 3 {
		t.Errorf("list has %d items, want 3", n)
	}
}

func TestAddingARecipeTwiceAddsTwice(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	id := upsert(t, env, stew(nil))
	fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id})
	got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id}))
	if got.Items[0].Quantity == nil || *got.Items[0].Quantity != "4" || len(groceryList(t, wall)) != 3 {
		t.Errorf("answer = %+v, want Beef 4 and still 3 items", got.Items)
	}
}

func TestServingsScaleOnlyAmountsAndNameTheRest(t *testing.T) {
	t.Parallel()
	third := stew(func(r *meals.SourceRecipe) {
		r.Ingredients = []meals.SourceIngredient{
			{Name: "Stock", Quantity: qty("0.333"), Unit: "cup"},
			{Name: "Pinch of salt", Text: "A pinch of salt"},
		}
		r.Steps = nil
	})
	cases := []struct {
		name     string
		servings *int
		qty      string
		unscaled []string
	}{
		{"a third for four, at six, is a half", kit.Ptr(6), "0.5", []string{"Pinch of salt"}},
		{"at twelve it is one", kit.Ptr(12), "1", []string{"Pinch of salt"}},
		{"at two it is a sixth", kit.Ptr(2), "0.167", []string{"Pinch of salt"}},
		{"the recipe's own servings change nothing and list none", kit.Ptr(4), "0.333", []string{}},
		{"no servings change nothing", nil, "0.333", []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			id := upsert(t, env, third)
			got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, env.AsDevice(t), wire.AddMealRecipeToList{RecipeID: id, Servings: c.servings}))
			if got.Items[0].Quantity == nil || *got.Items[0].Quantity != c.qty {
				t.Errorf("stock = %v, want %s", got.Items[0].Quantity, c.qty)
			}
			if got.Items[1].Quantity != nil {
				t.Errorf("a line as written gained an amount: %v", *got.Items[1].Quantity)
			}
			if !slices.Equal(got.Unscaled, c.unscaled) {
				t.Errorf("unscaled = %v, want %v", got.Unscaled, c.unscaled)
			}
		})
	}
}

func TestARecipeAddJoinsWhatIsOnTheListByNameAndUnit(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		before wire.AddMealGrocery
		items  int
		beef   string
	}{
		{"same unit adds", wire.AddMealGrocery{Name: "beef", Unit: "LB", Quantity: kit.Ptr("1")}, 3, "3"},
		{"another unit is its own item", wire.AddMealGrocery{Name: "Beef", Unit: "kg", Quantity: kit.Ptr("1")}, 4, "2"},
		{"no unit is its own item", wire.AddMealGrocery{Name: "Beef", Quantity: kit.Ptr("1")}, 4, "2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			wall := env.AsDevice(t)
			id := upsert(t, env, stew(nil))
			added(t, wall, c.before)
			got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id}))
			if got.Items[0].Quantity == nil || *got.Items[0].Quantity != c.beef {
				t.Errorf("beef = %v, want %s", got.Items[0].Quantity, c.beef)
			}
			if n := len(groceryList(t, wall)); n != c.items {
				t.Errorf("%d items, want %d", n, c.items)
			}
		})
	}
}

func TestOnlyTheIngredientsNamedAreAdded(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	id := upsert(t, env, stew(nil))
	r := read(t, env, id, "")
	got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, wall, wire.AddMealRecipeToList{
		RecipeID: id, IngredientIDs: []int64{r.Ingredients[1].ID, r.Ingredients[1].ID},
	}))
	if len(got.Items) != 1 || got.Items[0].Name != "Carrots" || len(groceryList(t, wall)) != 1 {
		t.Errorf("answer = %+v, want only Carrots, once", got.Items)
	}
}

func TestALineWithNoNameIsAddedUnderItsText(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("é", 100)
	env := moduletest.New(t)
	id := upsert(t, env, stew(func(r *meals.SourceRecipe) {
		r.Ingredients = []meals.SourceIngredient{{Text: " " + long + " "}}
		r.Steps = nil
	}))
	got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, env.AsDevice(t), wire.AddMealRecipeToList{RecipeID: id}))
	if got.Items[0].Name != strings.Repeat("é", 80) {
		t.Errorf("name = %q, want the text cut to 80", got.Items[0].Name)
	}
}

func TestTwoLinesOfOneThingAreOneItem(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(func(r *meals.SourceRecipe) {
		r.Ingredients = []meals.SourceIngredient{
			{Name: "Onion", Quantity: qty("1")}, {Name: "onion", Quantity: qty("2")},
		}
		r.Steps = nil
	}))
	got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, env.AsDevice(t), wire.AddMealRecipeToList{RecipeID: id}))
	if len(got.Items) != 1 || *got.Items[0].Quantity != "3" {
		t.Errorf("answer = %+v, want one Onion of 3", got.Items)
	}
}

func TestAddingARecipeIsRefusedWhole(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		build func(t *testing.T, env *apitest.Env, id int64) any
		want  int
	}{
		{"a recipe that is not there", func(_ *testing.T, _ *apitest.Env, _ int64) any {
			return wire.AddMealRecipeToList{RecipeID: 999999}
		}, http.StatusNotFound},
		{"an ingredient the recipe does not have, beside one it does", func(t *testing.T, env *apitest.Env, id int64) any {
			return wire.AddMealRecipeToList{RecipeID: id, IngredientIDs: []int64{read(t, env, id, "").Ingredients[0].ID, 999999}}
		}, http.StatusConflict},
		{"too many ids", func(_ *testing.T, _ *apitest.Env, id int64) any {
			ids := make([]int64, 61)
			for i := range ids {
				ids[i] = int64(i + 1)
			}
			return wire.AddMealRecipeToList{RecipeID: id, IngredientIDs: ids}
		}, http.StatusUnprocessableEntity},
		{"servings of zero", func(_ *testing.T, _ *apitest.Env, id int64) any {
			return wire.AddMealRecipeToList{RecipeID: id, Servings: kit.Ptr(0)}
		}, http.StatusUnprocessableEntity},
		{"servings of 201", func(_ *testing.T, _ *apitest.Env, id int64) any {
			return wire.AddMealRecipeToList{RecipeID: id, Servings: kit.Ptr(201)}
		}, http.StatusUnprocessableEntity},
		{"an empty list of ingredients", func(_ *testing.T, _ *apitest.Env, id int64) any {
			return map[string]any{"recipeId": id, "ingredientIds": []int64{}}
		}, http.StatusUnprocessableEntity},
		{"a bad date", func(_ *testing.T, _ *apitest.Env, id int64) any {
			return wire.AddMealRecipeToList{RecipeID: id, Date: kit.Ptr("next friday")}
		}, http.StatusUnprocessableEntity},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			wall := env.AsDevice(t)
			id := upsert(t, env, stew(nil))
			body := c.build(t, env, id)
			resp := fromRecipe(t, wall, body)
			apitest.WantStatus(t, resp, c.want)
			if c.want == http.StatusConflict {
				if typ := apitest.Decode[apitest.Problem](t, resp).Type; typ != "recipe_changed" {
					t.Errorf("type = %q, want recipe_changed", typ)
				}
			}
			if c.want != http.StatusOK && len(groceryList(t, wall)) != 0 {
				t.Errorf("a refused add left items on the list")
			}
		})
	}
}

func TestAnArchivedRecipeCannotBeAdded(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(nil))
	if err := meals.ArchiveSource(t.Context(), env.DB, "mealie-stew"); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, fromRecipe(t, env.AsDevice(t), wire.AddMealRecipeToList{RecipeID: id}), http.StatusNotFound)
}

func TestARecipeThatNeedsMoreThanTheListHoldsAddsNothing(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	id := upsert(t, env, stew(nil))
	for i := range meals.MaxOpenGroceries - 1 {
		added(t, wall, wire.AddMealGrocery{Name: "Thing " + strings.Repeat("x", i%5) + string(rune('a'+i/5%26)) + string(rune('a'+i/130))})
	}
	before := len(groceryList(t, wall))
	resp := fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id})
	apitest.WantStatus(t, resp, http.StatusConflict)
	if typ := apitest.Decode[apitest.Problem](t, resp).Type; typ != "" && typ != "about:blank" {
		t.Errorf("a full list has type %q, want none", typ)
	}
	if n := len(groceryList(t, wall)); n != before {
		t.Errorf("%d items after a refused add, want %d", n, before)
	}
}

func TestWhoAddsARecipeIsRecordedAndTheListIsTold(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	fi := env.Person(t, "Fi")
	id := upsert(t, env, stew(nil))
	published := env.Published(t)
	got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, env.AsPerson(t, fi.ID), wire.AddMealRecipeToList{RecipeID: id}))
	if got.Items[0].AddedBy == nil || *got.Items[0].AddedBy != fi.ID {
		t.Errorf("addedBy = %v, want %d", got.Items[0].AddedBy, fi.ID)
	}
	if got, want := published(), []string{"lists.item.added: lists,lists.1,meals", "meals.grocery.added: meals,lists,today"}; !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
	apitest.WantStatus(t, fromRecipe(t, env.Anonymous(), wire.AddMealRecipeToList{RecipeID: id}), http.StatusUnauthorized)
}

func TestTwoAddsOfOneRecipeAtOnceAreOneItemEachWithTheSum(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	id := upsert(t, env, stew(nil))
	const n = 8
	gate := make(chan struct{})
	var wg sync.WaitGroup
	statuses := make([]int, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			resp := fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id})
			statuses[i] = resp.StatusCode
			resp.Body.Close()
		}()
	}
	close(gate)
	wg.Wait()
	for _, s := range statuses {
		if s != http.StatusOK {
			t.Errorf("status = %d, want 200", s)
		}
	}
	items := groceryList(t, wall)
	if len(items) != 3 || items[0].Name != "Beef" || *items[0].Quantity != "16" {
		t.Errorf("list = %+v, want three items and Beef 16", items)
	}
}

func TestARecipeWithNoServingsAddsAsWrittenAndRefusesServings(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	wall := env.AsDevice(t)
	id := upsert(t, env, stew(func(r *meals.SourceRecipe) { r.Servings = nil }))
	resp := fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id, Servings: kit.Ptr(6)})
	if sentence := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); sentence != "This recipe does not say how many it serves." || len(groceryList(t, wall)) != 0 {
		t.Errorf("sentence %q, list %d; want the sentence and nothing added", sentence, len(groceryList(t, wall)))
	}
	got := apitest.Decode[wire.MealRecipeAdded](t, fromRecipe(t, wall, wire.AddMealRecipeToList{RecipeID: id}))
	if len(got.Items) != 3 || got.Items[0].Quantity == nil || *got.Items[0].Quantity != "2" || len(got.Unscaled) != 0 {
		t.Errorf("answer = %+v, want 3 items as written", got)
	}
}

func TestARecipeWithNoIngredientsAddsNothing(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	id := upsert(t, env, stew(func(r *meals.SourceRecipe) { r.Ingredients, r.Steps = nil, nil }))
	resp := fromRecipe(t, env.AsDevice(t), wire.AddMealRecipeToList{RecipeID: id})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.MealRecipeAdded](t, resp); len(got.Items) != 0 {
		t.Errorf("items = %+v, want none", got.Items)
	}
}
