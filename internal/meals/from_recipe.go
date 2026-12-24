package meals

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// typeRecipeChanged is the problem type of the 409 for ingredient ids the
// recipe no longer has. The list-full 409 has none.
const typeRecipeChanged = "recipe_changed"

// maxItemName is the longest a list item's name is.
const maxItemName = 80

func (s *Service) registerFromRecipeRoute(api huma.API) {
	huma.Register(api, kit.Op("add-meal-recipe-to-list", http.MethodPost, "/meals/groceries/from-recipe", "Add a recipe's ingredients to the list", "Meals", auth.CapWall,
		kit.Describe("Adds the recipe's ingredients, or the ones named in ingredientIds, to the list. Each is added as the "+
			"list adds anything: an open item with the same name and unit grows by the amount, otherwise a new item is made. "+
			"Adding the same recipe twice adds its amounts twice. Items made here carry the recipe and date; an item that "+
			"already was on the list keeps its own. servings scales amounts that were read as numbers; a line kept as written "+
			"is added as it is and named in unscaled. A line with no name is added under its own text, cut to 80 characters. "+
			"It is all or nothing: ids the recipe no longer has (the source replaced it) answer 409 and add nothing, the screen "+
			"reads the recipe again: that 409 has the problem type recipe_changed, the list-full one has none. A recipe that is gone or archived is 404; a list at its 200 open items is 409. "+
			"A recipe with no ingredients answers 200 with no items. servings on a recipe that does not say how many it serves is 422 "+
			"and adds nothing; left out, every line is added as written. servings equal to the recipe's own keeps every amount exact. "+
			"Anyone at an enrolled screen may add; addedBy is the person signed in, absent at a bare wall."),
		kit.Tells(eventGroceryAdded, ID, "today")), s.addRecipeToList)
}

type addRecipeInput struct{ Body wire.AddMealRecipeToList }

type addedOutput struct{ Body wire.MealRecipeAdded }

func (s *Service) addRecipeToList(ctx context.Context, in *addRecipeInput) (*addedOutput, error) {
	b := &in.Body
	g := grocery{RecipeID: &b.RecipeID}
	if b.Date != nil {
		d, err := kit.ParseDate("date", *b.Date)
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		g.ForDate = &d
	}
	if actor, ok := kit.Actor(ctx); ok {
		g.AddedBy = &actor
	}
	now := s.deps.Clock.Now()
	var out *addedOutput
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockGroceries(ctx, tx); err != nil {
			return err
		}
		r, err := getRecipe(ctx, tx, b.RecipeID)
		if err != nil {
			return err
		}
		ings, err := recipeIngredients(ctx, tx, b.RecipeID)
		if err != nil {
			return err
		}
		picked, err := pickIngredients(ings, b.IngredientIDs)
		if err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, "drop old ticked groceries",
			`DELETE FROM grocery_items WHERE ticked_at IS NOT NULL AND ticked_at <= $1`, now.Add(-tickedKeep)); err != nil {
			return err
		}
		if b.Servings != nil && r.Servings == nil {
			return kit.Invalid("This recipe does not say how many it serves.")
		}
		// Asking for the recipe's own servings keeps every amount exact.
		scale := b.Servings != nil && *b.Servings != *r.Servings
		var want *int
		if scale {
			want = b.Servings
		}
		var order []int64
		touched := map[int64]grocery{}
		unscaled := []string{}
		for i := range picked {
			item := g
			unscale := fillFromIngredient(&item, &picked[i], want, scaleBase(r.Servings))
			if unscale && scale {
				unscaled = append(unscaled, item.Name)
			}
			put, err := s.putOne(ctx, tx, &item, now)
			if err != nil {
				return err
			}
			if _, seen := touched[put.ID]; !seen {
				order = append(order, put.ID)
			}
			touched[put.ID] = put
		}
		out = &addedOutput{Body: wire.MealRecipeAdded{Items: make([]wire.MealGroceryItem, 0, len(order)), Unscaled: unscaled}}
		for _, id := range order {
			t := touched[id]
			out.Body.Items = append(out.Body.Items, toGroceryWire(ctx, &t))
		}
		return nil
	})
	err = kit.When(err, store.ErrConflict, "That is already on the list.")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// putOne grows the open item of the same name and unit, or makes the item.
// The list's lock is already held.
func (s *Service) putOne(ctx context.Context, tx store.Tx, g *grocery, now time.Time) (grocery, error) {
	merged, err := mergeGrocery(ctx, tx, g.Name, g.Unit, g.Milli)
	if err == nil {
		return merged, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return grocery{}, err
	}
	made, err := insertGrocery(ctx, tx, g, now)
	if errors.Is(err, store.ErrNotFound) {
		return grocery{}, kit.Refuse("The list is full.")
	}
	return made, err
}

// pickIngredients is the ingredients to add, in the recipe's order, each once.
// With no ids, all of them. An id the recipe does not have is a refusal: the
// source may have replaced the recipe, and ids do not survive that.
func pickIngredients(all []ingredient, ids []int64) ([]ingredient, error) {
	if ids == nil {
		return all, nil
	}
	want := map[int64]bool{}
	for _, id := range ids {
		want[id] = true
	}
	out := make([]ingredient, 0, len(want))
	for i := range all {
		if want[all[i].ID] {
			out = append(out, all[i])
			delete(want, all[i].ID)
		}
	}
	if len(want) > 0 {
		return nil, kit.RefuseAs(typeRecipeChanged, "This recipe changed. Reload it and pick again.")
	}
	return out, nil
}

// scaleBase is the recipe's servings to scale from, or 0 when it has none.
func scaleBase(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// fillFromIngredient sets an item's name, amount, unit and note from a line.
// It reports true when the line has no amount to scale.
func fillFromIngredient(g *grocery, i *ingredient, servings *int, base int) bool {
	g.Name = kit.PlainText(i.Name)
	if g.Name == "" {
		g.Name = cutRunes(kit.PlainText(i.Text), maxItemName)
	}
	g.Unit, g.Note, g.Milli = i.Unit, i.Note, nil
	if i.Milli == nil {
		return true
	}
	m := quantity.Quantity(*i.Milli)
	if servings != nil && base > 0 {
		m = scaleAmount(m, *servings, base)
	}
	g.Milli = kit.Ptr(m.Reveal())
	return false
}

func cutRunes(s string, n int) string {
	for utf8.RuneCountInString(s) > n {
		_, w := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-w]
	}
	return strings.TrimSpace(s)
}

// scaleAmount is an amount times servings over base, rounded to the nearest
// thousandth, and to a whole number when that is a thousandth away: 1/3 kept as
// 0.333 for 4, at 6 servings is 0.5, and at 12 is 1. It stays within 0.001 to
// the most an amount may be.
func scaleAmount(q quantity.Quantity, servings, base int) quantity.Quantity {
	num, den := q.Reveal()*int64(servings), int64(base)
	m := (2*num + den) / (2 * den)
	if r := m % quantity.Scale; r >= quantity.Scale-1 || r <= 1 && m > quantity.Scale {
		m = (m + quantity.Scale/2) / quantity.Scale * quantity.Scale
	}
	return quantity.Quantity(min(max(m, 1), maxQuantity))
}
