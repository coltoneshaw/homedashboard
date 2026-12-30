package meals

import (
	"context"
	"net/http"
	"strings"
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
		kit.Tells(eventGroceryAdded, ID, kit.ListsTopic, "today")), s.addRecipeToList)
}

type addRecipeInput struct{ Body wire.AddMealRecipeToList }

type addedOutput struct{ Body wire.MealRecipeAdded }

func (s *Service) addRecipeToList(ctx context.Context, in *addRecipeInput) (*addedOutput, error) {
	out, err := s.recipeToList(ctx, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// recipeToList checks the recipe and the lines asked for, then puts them on
// the list in one go (kit's AddAll): all or nothing.
func (s *Service) recipeToList(ctx context.Context, b *wire.AddMealRecipeToList) (*addedOutput, error) {
	base := kit.ListRow{Ref: recipeRef(b.RecipeID)}
	if b.Date != nil {
		d, err := kit.ParseDate("date", *b.Date)
		if err != nil {
			return nil, err
		}
		base.Day = &d
	}
	list, err := s.theList(ctx)
	if err != nil {
		return nil, err
	}
	r, err := getRecipe(ctx, s.deps.DB, b.RecipeID)
	if err != nil {
		return nil, err
	}
	ings, err := recipeIngredients(ctx, s.deps.DB, b.RecipeID)
	if err != nil {
		return nil, err
	}
	picked, err := pickIngredients(ings, b.IngredientIDs)
	if err != nil {
		return nil, err
	}
	if b.Servings != nil && r.Servings == nil {
		return nil, kit.Invalid("This recipe does not say how many it serves.")
	}
	// Asking for the recipe's own servings keeps every amount exact.
	scale := b.Servings != nil && *b.Servings != *r.Servings
	var want *int
	if scale {
		want = b.Servings
	}
	rows := make([]kit.ListRow, 0, len(picked))
	unscaled := []string{}
	for i := range picked {
		row := base
		if fillFromIngredient(&row, &picked[i], want, scaleBase(r.Servings)) && scale {
			unscaled = append(unscaled, row.Name)
		}
		rows = append(rows, row)
	}
	puts, err := kit.Lists(s.deps).AddAll(ctx, list, rows)
	if err != nil {
		return nil, err
	}
	// Each item once, where it first came, as it is after the last line.
	var order []int64
	last := map[int64]store.ListItem{}
	for i := range puts {
		p := &puts[i]
		if _, seen := last[p.Item.ID]; !seen {
			order = append(order, p.Item.ID)
		}
		last[p.Item.ID] = p.Item
	}
	items := make([]store.ListItem, 0, len(order))
	for _, id := range order {
		items = append(items, last[id])
	}
	ws, err := s.groceryWires(ctx, items)
	if err != nil {
		return nil, err
	}
	return &addedOutput{Body: wire.MealRecipeAdded{Items: ws, Unscaled: unscaled}}, nil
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

// fillFromIngredient sets a row's name, amount, unit and note from a line.
// It reports true when the line has no amount to scale.
func fillFromIngredient(row *kit.ListRow, i *ingredient, servings *int, base int) bool {
	row.Name = kit.PlainText(i.Name)
	if row.Name == "" {
		row.Name = cutRunes(kit.PlainText(i.Text), maxItemName)
	}
	row.Unit, row.Note, row.Amount = i.Unit, i.Note, ""
	if i.Milli == nil {
		return true
	}
	m := quantity.Quantity(*i.Milli)
	if servings != nil && base > 0 {
		m = scaleAmount(m, *servings, base)
	}
	row.Amount = m.Text(3)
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
