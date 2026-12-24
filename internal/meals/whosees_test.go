package meals_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// lockedWith opens a screen, has a parent lock it, and returns a client of
// that screen with who signed in (0 for nobody).
func (w *prepWorld) lockedWith(t *testing.T, who int64) *apitest.Client {
	t.Helper()
	wall := w.env.AsDevice(t)
	open := func(id int64) *apitest.Client {
		token, _, err := w.env.Auth.OpenPinSession(t.Context(), wall.DeviceID, id)
		if err != nil {
			t.Fatal(err)
		}
		c := wall.With("X-Signed-In", "yes")
		c.SetCookie(auth.PinCookieName, token)
		return c
	}
	apitest.WantStatus(t, apitest.Do(t, open(w.alex), http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	if who == 0 {
		return wall
	}
	return open(who)
}

// canTick on a step and the tick route say the same, for every reader and
// every step: where it is true the route takes the tick, where it is false it
// refuses. The bare wall differs on purpose: canTick is true because the tick
// then asks which of you. A kid-locked screen is the platform's 423, which
// canTick does not look at.
func TestCanTickIsWhatTheTickRouteDoes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		client func(w *prepWorld, t *testing.T) *apitest.Client
		// can is canTick on Fi's step and on Wren's; status is the route's answer.
		fi, wren             bool
		fiStatus, wrenStatus int
	}{
		{"a parent", func(w *prepWorld, _ *testing.T) *apitest.Client { return w.parent }, true, true, 200, 200},
		{"Fi", func(w *prepWorld, _ *testing.T) *apitest.Client { return w.kidFi }, true, false, 200, 403},
		{"Wren", func(w *prepWorld, _ *testing.T) *apitest.Client { return w.kidW }, false, true, 403, 200},
		{"the bare wall asks who first", func(w *prepWorld, _ *testing.T) *apitest.Client { return w.wall }, true, true, 409, 409},
		{"a kid-locked wall with nobody signed in", func(w *prepWorld, t *testing.T) *apitest.Client { return w.lockedWith(t, 0) }, true, true, 423, 423},
		{"a kid-locked wall with Fi", func(w *prepWorld, t *testing.T) *apitest.Client { return w.lockedWith(t, w.fi) }, true, false, 423, 423},
		{"a read token", func(w *prepWorld, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false, false, 403, 403},
		{"a write token", func(w *prepWorld, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, false, false, 403, 403},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newPrepWorld(t)
			cook := w.fi
			steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &cook})
			fiStep, wrenStep := steps[0].ID, steps[1].ID
			apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, givePath(wrenStep), wire.GiveMealPrep{PersonID: &w.wren}), http.StatusOK)
			c := tc.client(w, t)
			day := w.today.AddDays(6)
			byID := map[int64]wire.MealPlanPrep{}
			for _, p := range readDays(t, c, day, day)[0].Prep {
				byID[p.ID] = p
			}
			for _, row := range []struct {
				id     int64
				can    bool
				status int
			}{{fiStep, tc.fi, tc.fiStatus}, {wrenStep, tc.wren, tc.wrenStatus}} {
				if got := byID[row.id].CanTick; got != row.can {
					t.Errorf("canTick on step %d = %v, want %v", row.id, got, row.can)
				}
				resp := apitest.Do(t, c, http.MethodPut, tickPath(row.id), nil)
				apitest.WantStatus(t, resp, row.status)
				if row.status != http.StatusConflict && row.status != http.StatusLocked && row.can != (row.status == http.StatusOK) {
					t.Errorf("canTick %v on step %d but the route answered %d", row.can, row.id, row.status)
				}
			}
		})
	}
}

// A kid tapping a sibling's step is told it is not theirs, not that they may
// not see it: they can see it.
func TestASiblingsStepIsRefusedInTheHousesWords(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	steps := w.plan(t, 6, wire.SetMealPlanDay{RecipeID: &w.recipe, CookPersonID: &w.wren})
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		resp := apitest.Do(t, w.kidFi, method, tickPath(steps[0].ID), nil)
		apitest.WantStatus(t, resp, http.StatusForbidden)
		if got := apitest.Decode[map[string]any](t, resp)["detail"]; got != kit.NotYours {
			t.Errorf("%s: sentence = %v", method, got)
		}
	}
}

// A person made inactive is never a day's cook: refused on write, and a cook
// who goes inactive after is not named on the plan.
func TestAnInactiveCookIsRefusedAndNeverNamed(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	exec(t, w.env, `UPDATE people SET active = FALSE WHERE id = $1`, w.wren)
	resp := putDay(t, w.parent, w.today.AddDays(5), wire.SetMealPlanDay{Title: str("Soup"), CookPersonID: &w.wren})
	apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
	if got := apitest.Decode[map[string]any](t, resp)["detail"]; got != "That cook is not someone in the family." {
		t.Errorf("sentence = %v", got)
	}
	// Read: a cook who is switched off later.
	apitest.WantStatus(t, putDay(t, w.parent, w.today.AddDays(6), wire.SetMealPlanDay{Title: str("Stew"), CookPersonID: &w.jo}), http.StatusOK)
	exec(t, w.env, `UPDATE people SET active = FALSE WHERE id = $1`, w.jo)
	if got := readDays(t, w.wall, w.today.AddDays(6), w.today.AddDays(6))[0].CookPersonID; got != nil {
		t.Errorf("the plan names the inactive cook %d", *got)
	}
}

// A grocery item never names an inactive person as the one who added or
// ticked it.
func TestGroceriesNeverNameAnInactivePerson(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	item := added(t, w.kidFi, wire.AddMealGrocery{Name: "Milk"})
	apitest.WantStatus(t, apitest.Do(t, w.kidFi, http.MethodPut, itemPath(item.ID, "/done"), nil), http.StatusNoContent)
	if got := groceryList(t, w.wall)[0]; got.AddedBy == nil || got.TickedBy == nil {
		t.Fatalf("before: %+v", got)
	}
	exec(t, w.env, `UPDATE people SET active = FALSE WHERE id = $1`, w.fi)
	if got := groceryList(t, w.wall)[0]; got.AddedBy != nil || got.TickedBy != nil {
		t.Errorf("after: addedBy %v, tickedBy %v", got.AddedBy, got.TickedBy)
	}
}

// prepCount is how many get-ahead steps a recipe has, on the list and on the
// recipe.
func TestARecipeSaysHowManyGetAheadSteps(t *testing.T) {
	t.Parallel()
	w := newPrepWorld(t)
	bare := upsert(t, w.env, stew(func(r *meals.SourceRecipe) { r.SourceID, r.Title = "other", "Another" }))
	list := apitest.Decode[wire.MealRecipeList](t, apitest.Do(t, w.wall, http.MethodGet, recipesPath, nil))
	got := map[int64]int{}
	for _, r := range list.Recipes {
		got[r.ID] = r.PrepCount
	}
	if got[w.recipe] != 3 || got[bare] != 0 {
		t.Errorf("list prepCount = %v", got)
	}
	if one := read(t, w.env, w.recipe, ""); one.PrepCount != 3 {
		t.Errorf("recipe prepCount = %d", one.PrepCount)
	}
}
