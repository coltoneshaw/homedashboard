package meals_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A seed gives six recipes with ingredients and steps, and a second adds none.
func TestSeedGivesSixRecipes(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	for range 2 {
		if err := new(meals.Service).Seed(t.Context(), senv); err != nil {
			t.Fatal(err)
		}
	}
	wall := env.AsDevice(t)
	list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, wall, http.MethodGet, recipesPath, nil))
	if len(list.Recipes) != 6 {
		t.Fatalf("%d recipes, want 6", len(list.Recipes))
	}
	prep := 0
	for _, s := range list.Recipes {
		r := apitest.Decode[wire.MealRecipe](t, apitest.Do(t, wall, http.MethodGet, recipePath(s.ID), nil))
		if len(r.Ingredients) < 5 || len(r.Steps) < 3 {
			t.Errorf("%s has %d ingredients and %d steps", r.Title, len(r.Ingredients), len(r.Steps))
		}
		prep += len(r.Prep)
	}
	if prep == 0 {
		t.Error("no recipe has a prep step")
	}
	days := readDays(t, wall, today, today.AddDays(6))
	planned, free, noRecipe := 0, 0, 0
	for _, d := range days {
		switch {
		case !d.Planned:
			free++
		case d.RecipeID == nil:
			noRecipe++
			planned++
		default:
			planned++
		}
	}
	if len(days) != 7 || planned != 5 || free != 2 || noRecipe != 1 {
		t.Errorf("seeded week = %d planned, %d open, %d without a recipe", planned, free, noRecipe)
	}
}
