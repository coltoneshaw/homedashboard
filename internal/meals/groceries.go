package meals

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The list's limits.
const (
	// MaxOpenGroceries is the most open items the list holds.
	MaxOpenGroceries = 200
	// tickedKeep is how long a ticked item is kept, so it can be unticked.
	tickedKeep = 14 * 24 * time.Hour
)

// eventGroceryAdded is what adding from a recipe, and Talk, tells.
const eventGroceryAdded = "meals.grocery.added"

// groceryKind is the kind of the one grocery list. The migration that
// moved the list onto the platform's lists made it, and the schema holds it
// to one open list of the kind, so meals finds it by kind (theList).
const groceryKind = "meals.groceries"

// ListKinds is the grocery list's kind (home.Lister): amounts, a store, a
// note and a day; a thing already open grows instead of coming twice; 200
// open; a ticked one kept 14 days so it can be put back.
func (s *Service) ListKinds() []home.ListKind {
	return []home.ListKind{{
		Key:           groceryKind,
		Label:         "Groceries",
		Fields:        []home.ListField{home.ListAmount, home.ListLabel, home.ListNote, home.ListDay},
		LabelName:     "Store",
		Merges:        true,
		Cap:           MaxOpenGroceries,
		Ticks:         true,
		TidyAfterDays: int(tickedKeep / (24 * time.Hour)),
		Open:          true,
		ModuleManaged: true,
		Single:        true,
		Topics:        []string{"today"}, // Today shows what is still to buy
	}}
}

var _ home.Lister = (*Service)(nil)

// theList is the grocery list's id for the reader, or store.ErrNotFound.
func (s *Service) theList(ctx context.Context) (int64, error) {
	views, err := kit.Lists(s.deps).ByKind(ctx, groceryKind)
	if err != nil {
		return 0, fmt.Errorf("meals: grocery list: %w", err)
	}
	if len(views) == 0 {
		return 0, fmt.Errorf("meals: grocery list: %w", store.ErrNotFound)
	}
	return views[0].ID, nil
}

// recipeRef is the ref a list row keeps for the recipe it came from.
func recipeRef(id int64) string { return strconv.FormatInt(id, 10) }

// groceryWires builds the wire items. An item names its recipe only while
// the recipe is there, archived or not, as the old recipe column did.
func (s *Service) groceryWires(ctx context.Context, items []store.ListItem) ([]wire.MealGroceryItem, error) {
	refs := make([]int64, 0, len(items))
	for i := range items {
		if id, err := strconv.ParseInt(items[i].Ref, 10, 64); err == nil && id > 0 {
			refs = append(refs, id)
		}
	}
	have, err := recipesThere(ctx, s.deps.DB, refs)
	if err != nil {
		return nil, fmt.Errorf("meals: grocery recipes: %w", err)
	}
	out := make([]wire.MealGroceryItem, 0, len(items))
	for i := range items {
		it := &items[i]
		w := wire.MealGroceryItem{
			ID: it.ID, Name: it.Name, Unit: it.Unit, Store: it.Label, Note: it.Note,
			IsGot: it.TickedAt != nil, CanRemove: kit.CanRemove(ctx, it),
		}
		if id, err := strconv.ParseInt(it.Ref, 10, 64); err == nil && have[id] {
			w.RecipeID = kit.Ptr(id)
		}
		if it.AddedBy != 0 {
			w.AddedBy = kit.Ptr(it.AddedBy)
		}
		if it.TickedAt != nil && it.TickedBy != 0 {
			w.TickedBy = kit.Ptr(it.TickedBy)
		}
		if it.Milli != nil {
			w.Quantity = kit.Ptr(amountText(quantity.Quantity(*it.Milli)))
		}
		if it.Day != nil {
			w.ForDate = kit.Ptr(it.Day.String())
		}
		out = append(out, w)
	}
	return out, nil
}

// addToList is Talk's add: the list's add (the merge of one already open,
// the full list's 409 and who added it), answered as the list shows it. Its
// errors are not yet kit.Fail'd.
func (s *Service) addToList(ctx context.Context, row *kit.ListRow) (wire.MealGroceryItem, error) {
	id, err := s.theList(ctx)
	if err != nil {
		return wire.MealGroceryItem{}, err
	}
	it, _, err := kit.Lists(s.deps).Add(ctx, id, row)
	if err != nil {
		return wire.MealGroceryItem{}, err
	}
	ws, err := s.groceryWires(ctx, []store.ListItem{it})
	if err != nil {
		return wire.MealGroceryItem{}, err
	}
	return ws[0], nil
}

// toBuyBetween is what each day from one date to another still needs from the
// store: its open items, counted, and the first by creation. A reader who
// may not see the list is told of nothing to buy.
func (s *Service) toBuyBetween(ctx context.Context, from, to dates.Date) (map[dates.Date]wire.MealToBuy, error) {
	out := make(map[dates.Date]wire.MealToBuy)
	id, err := s.theList(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	_, items, err := kit.Lists(s.deps).Items(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	// Items gives the open rows first, in the order they were added.
	for i := range items {
		it := &items[i]
		if it.TickedAt != nil || it.Day == nil || it.Day.Before(from) || to.Before(*it.Day) {
			continue
		}
		b := out[*it.Day]
		if b.Count == 0 {
			b.FirstName = it.Name
		}
		b.Count++
		out[*it.Day] = b
	}
	return out, nil
}
