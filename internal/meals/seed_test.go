package meals_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/mock/mealie"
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
		if err := bareSeeder(senv).Seed(t.Context(), senv); err != nil {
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
	days := readDays(t, wall, today.Monday(), today.Monday().AddDays(9))
	if len(days) != 10 {
		t.Errorf("%d days planned for the seed, want 10", len(days))
	}
	copied := 0
	for _, d := range days {
		copied += len(d.Prep)
	}
	if n := count(t, env, "meal_prep_steps"); n != copied {
		t.Errorf("%d prep rows but the plan shows %d", n, copied)
	}
}

// The seed plans the week around today: Monday to Sunday, then the next three
// days, so a day early in the week is never empty. Past days get dinners too.
func TestSeedPlansTheWeekAroundToday(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		today dates.Date
	}{
		{"a Monday", dates.New(2027, time.March, 15)},
		{"a Wednesday", dates.New(2027, time.March, 17)},
		{"a Sunday", dates.New(2027, time.March, 21)},
	}
	// Offsets from that Monday. Offsets 2, 5 and 9 are open; offset 3 has a
	// title and no recipe; the rest have a dinner.
	open := map[int]bool{2: true, 5: true, 9: true}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			env.People(t)
			monday := c.today.Monday()
			senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: c.today, W: monday}
			for range 2 {
				if err := bareSeeder(senv).Seed(t.Context(), senv); err != nil {
					t.Fatal(err)
				}
			}
			wall := env.AsDevice(t)
			days := readDays(t, wall, monday, monday.AddDays(9))
			if len(days) != 10 {
				t.Fatalf("%d days, want 10", len(days))
			}
			for i, d := range days {
				if want := monday.AddDays(i).String(); d.Date != want {
					t.Fatalf("day %d is %s, want %s", i, d.Date, want)
				}
				if open[i] == d.Planned {
					t.Errorf("%s planned = %t, want %t", d.Date, d.Planned, !open[i])
				}
				if i == 3 && d.RecipeID != nil {
					t.Errorf("%s has a recipe, want a title only", d.Date)
				}
				if d.Planned && i != 3 && d.RecipeID == nil {
					t.Errorf("%s has no recipe", d.Date)
				}
			}
		})
	}
}

// Quantities are thousandths: a seeded one under a tenth is a slip (6 for six
// bananas reads as 0.006). None is meant to be.
func TestNoSeededQuantityIsUnderATenth(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	if err := bareSeeder(senv).Seed(t.Context(), senv); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"meal_recipe_ingredients", "list_items"} {
		t.Run(table, func(t *testing.T) {
			if n := count(t, env, table+" WHERE quantity_milli < 100"); n != 0 {
				t.Errorf("%d seeded quantities are under 0.1", n)
			}
			if n := count(t, env, table+" WHERE quantity_milli IS NOT NULL"); n == 0 {
				t.Error("no seeded quantities to check")
			}
		})
	}
}

// A seed puts a few things in stock, ready dinners among them, and a second
// seed adds none.
func TestSeedPutsStockInTheHouse(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.People(t)
	today := dates.Of(apitest.Now.In(time.UTC))
	senv := &seed.Env{DB: env.DB, Clock: env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
	for range 2 {
		if err := bareSeeder(senv).Seed(t.Context(), senv); err != nil {
			t.Fatal(err)
		}
	}
	items := apitest.Decode[wire.MealStockList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/meals/stock", nil)).Items
	ready := 0
	for _, it := range items {
		if it.IsMeal {
			ready++
		}
	}
	if len(items) != 5 || ready != 3 {
		t.Errorf("stock = %+v, want 5 rows, 3 of them ready dinners", items)
	}
}

// With Mealie connected the seed writes no recipe and no dinner from a
// stand-in id, but still fills the groceries and the stock. With nothing
// connected it fills every table, and a second seed changes nothing.
func TestSeedOnALiveMealieAddsNoStandInRecipes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name      string
		connected bool
	}{{"nothing connected", false}, {"mealie connected", true}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var w *world
			if c.connected {
				w = newWorld(t, mealie.Token, "")
				if got := w.sync(t); got != http.StatusOK {
					t.Fatalf("sync = %d", got)
				}
				if w.state(t).State != "connected" {
					t.Fatalf("state = %q, want connected", w.state(t).State)
				}
			} else {
				w = &world{env: moduletest.New(t)}
				w.env.People(t)
			}
			m, ok := w.env.Modules.Find("meals")
			if !ok {
				t.Fatal("no meals module")
			}
			var svc seeder
			for _, s := range m.Services {
				if v, ok := s.(seeder); ok {
					svc = v
				}
			}
			today := dates.Of(apitest.Now.In(time.UTC))
			senv := &seed.Env{DB: w.env.DB, Clock: w.env.Clock, Loc: time.UTC, Today: today, W: today.Monday()}
			before := count(t, w.env, "meal_recipes")
			for range 2 {
				if err := svc.Seed(t.Context(), senv); err != nil {
					t.Fatal(err)
				}
			}
			recipes := count(t, w.env, "meal_recipes") - before
			linked := count(t, w.env, "meal_plan WHERE recipe_id IS NOT NULL")
			if c.connected {
				if recipes != 0 || linked != 0 {
					t.Errorf("added %d recipes and %d planned dinners, want none", recipes, linked)
				}
			} else if recipes != 6 || linked == 0 {
				t.Errorf("added %d recipes and %d planned dinners, want 6 and some", recipes, linked)
			}
			for _, table := range []string{"list_items", "meal_stock"} {
				if count(t, w.env, table) == 0 {
					t.Errorf("%s is empty", table)
				}
			}
		})
	}
}

type seeder interface {
	Seed(ctx context.Context, env *seed.Env) error
}

// bareSeeder is a meals service over the seed's database with no sources:
// nothing is connected, as on a fresh install.
func bareSeeder(senv *seed.Env) seeder {
	log := slog.New(slog.DiscardHandler)
	src := &home.Sources{ListKinds: new(meals.Service).ListKinds()}
	return meals.New(home.Deps{DB: senv.DB, Clock: senv.Clock, Bus: events.NewBus(senv.Clock, log), Log: log, Src: src})
}
