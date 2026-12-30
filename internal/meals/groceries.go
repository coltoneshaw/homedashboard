package meals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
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

// The events a list write tells.
const (
	eventGroceryAdded    = "meals.grocery.added"
	eventGroceryTicked   = "meals.grocery.ticked"
	eventGroceryUnticked = "meals.grocery.unticked"
	eventGroceryRemoved  = "meals.grocery.removed"
	eventGroceryCleared  = "meals.grocery.cleared"
)

// registerGroceryRoutes wires the list's endpoints. The list is the
// platform's (kit.Lists): each write also tells the lists topics, so a tile
// of it on /lists keeps in step. Any enrolled screen reads,
// adds, ticks and unticks. Only a parent clears the ticked ones (CapParent: a
// bare wall is answered parent_needed, and X-Parent-Pin on the one write is
// accepted). Removing one item is a parent, or the signed-in person who added
// it while it is still open (mayRemove).
func (s *Service) registerGroceryRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-meal-groceries", http.MethodGet, "/meals/groceries", "The grocery list", "Meals", auth.CapWall,
		kit.Describe("Open items first, in the order they were added, then ticked ones, newest first. A ticked item older than "+
			"14 days is not sent. quantity is text as recipes send it, left out when there is none. The list starts empty and "+
			"only fills when someone adds to it.")), s.listGroceries)
	huma.Register(api, kit.Op("add-meal-grocery", http.MethodPost, "/meals/groceries", "Add to the grocery list", "Meals", auth.CapWall,
		kit.Status(http.StatusCreated),
		kit.Describe("Answers 201 with the new item. An open item with the same name and unit (case and the space around "+
			"them ignored) is not added twice: when both have a quantity it gains this one; when only one has a quantity the item "+
			"keeps the one that exists (its own if it had one, else the new one is taken); its store, note and day stay as they "+
			"were. That answers 200 with that item and its new quantity. "+
			"The list holds 200 open items: past that, 409. Anyone at an enrolled screen may add, a signed-in kid included. "+
			"addedBy is the person signed in and is absent at a bare wall. "+
			"Ticked items older than 14 days are removed on the way."),
		kit.Tells(eventGroceryAdded, ID, kit.ListsTopic, "today")), s.addGrocery)
	s.registerFromRecipeRoute(api)
	huma.Register(api, kit.Op("tick-meal-grocery", http.MethodPut, "/meals/groceries/{id}/done", "Tick an item off", "Meals", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("Marks the item got, by the person signed in. 204 when it is ticked already."),
		kit.Tells(eventGroceryTicked, ID, kit.ListsTopic, "today")), s.tickGrocery)
	huma.Register(api, kit.Op("untick-meal-grocery", http.MethodDelete, "/meals/groceries/{id}/done", "Put an item back", "Meals", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("Makes a ticked item open again. 409 when another open item has the same name and unit now: it is "+
			"not merged, and the ticked one stays ticked. 204 when it is open already."),
		kit.Tells(eventGroceryUnticked, ID, kit.ListsTopic, "today")), s.untickGrocery)
	huma.Register(api, kit.Op("remove-meal-grocery", http.MethodDelete, "/meals/groceries/{id}", "Take an item off the list", "Meals", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("A parent may, and so may the signed-in person who added the item while it is still open. Anyone else, "+
			"a bare wall included, is refused: parent_needed where a parent could step in with a PIN. Each item says "+
			"canRemove for the reader."),
		kit.Tells(eventGroceryRemoved, ID, kit.ListsTopic, "today")), s.removeGrocery)
	huma.Register(api, kit.Op("clear-meal-groceries", http.MethodDelete, "/meals/groceries/done", "Clear the ticked items", "Meals", auth.CapParent,
		kit.Status(http.StatusNoContent),
		kit.Describe("Removes every ticked item. Parents only. 204 when there were none."),
		kit.Tells(eventGroceryCleared, ID, kit.ListsTopic, "today")), s.clearGroceries)
}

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

type groceryListOutput struct{ Body wire.MealGroceryList }

func (s *Service) listGroceries(ctx context.Context, _ *struct{}) (*groceryListOutput, error) {
	id, err := s.theList(ctx)
	if errors.Is(err, store.ErrNotFound) {
		// A parent hid the list from this reader: an empty list, as Meals'
		// screens draw one, and every write to it is a 404.
		return &groceryListOutput{Body: wire.MealGroceryList{Items: []wire.MealGroceryItem{}}}, nil
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	_, items, err := kit.Lists(s.deps).Items(ctx, id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	ws, err := s.groceryWires(ctx, items)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &groceryListOutput{Body: wire.MealGroceryList{Items: ws}}, nil
}

type addGroceryInput struct{ Body wire.AddMealGrocery }

type groceryOutput struct {
	Status int `json:"-"`
	Body   wire.MealGroceryItem
}

func (s *Service) addGrocery(ctx context.Context, in *addGroceryInput) (*groceryOutput, error) {
	out, err := s.addToList(ctx, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// addToList is the add the endpoint and a typed sentence (Talk) share: the
// checks, then the list's add (the merge of one already open, the full
// list's 409 and who added it). Its errors are not yet kit.Fail'd; each
// caller answers its own way.
func (s *Service) addToList(ctx context.Context, body *wire.AddMealGrocery) (*groceryOutput, error) {
	row, err := checkedGrocery(body)
	if err != nil {
		return nil, err
	}
	id, err := s.theList(ctx)
	if err != nil {
		return nil, err
	}
	it, merged, err := kit.Lists(s.deps).Add(ctx, id, &row)
	if err != nil {
		return nil, err
	}
	ws, err := s.groceryWires(ctx, []store.ListItem{it})
	if err != nil {
		return nil, err
	}
	status := http.StatusCreated
	if merged {
		status = http.StatusOK
	}
	return &groceryOutput{Status: status, Body: ws[0]}, nil
}

// checkedGrocery reads a body into a list row, in the list's own sentences.
func checkedGrocery(b *wire.AddMealGrocery) (kit.ListRow, error) {
	row := kit.ListRow{
		Name: kit.PlainText(b.Name), Unit: kit.PlainText(b.Unit),
		Label: kit.PlainText(b.Store), Note: kit.PlainText(b.Note),
	}
	if row.Name == "" {
		return row, kit.Invalid("Give the item a name.")
	}
	if b.Quantity != nil && strings.TrimSpace(*b.Quantity) != "" {
		q, err := quantity.Parse(strings.TrimSpace(*b.Quantity))
		if err != nil || q <= 0 || q > maxQuantity {
			return row, kit.Invalid("The amount must be a number above 0 with at most three decimal places.")
		}
		row.Amount = strings.TrimSpace(*b.Quantity)
	}
	if b.ForDate != nil {
		d, err := kit.ParseDate("forDate", *b.ForDate)
		if err != nil {
			return row, err
		}
		row.Day = &d
	}
	return row, nil
}

type groceryIDInput struct {
	ID int64 `path:"id" minimum:"1"`
}

// onList runs a write on one item of the grocery list.
func (s *Service) onList(ctx context.Context, do func(k kit.ListsKit, list int64) error) (*struct{}, error) {
	id, err := s.theList(ctx)
	if err == nil {
		err = do(kit.Lists(s.deps), id)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// tickGrocery marks an item got. One ticked already keeps who and when.
func (s *Service) tickGrocery(ctx context.Context, in *groceryIDInput) (*struct{}, error) {
	return s.onList(ctx, func(k kit.ListsKit, list int64) error { return k.Tick(ctx, list, in.ID) })
}

// untickGrocery puts an item back: it counts against the cap like an add.
func (s *Service) untickGrocery(ctx context.Context, in *groceryIDInput) (*struct{}, error) {
	return s.onList(ctx, func(k kit.ListsKit, list int64) error { return k.Untick(ctx, list, in.ID) })
}

// removeGrocery takes an item off: a parent, or the signed-in person who
// added it while it is open (kit.CanRemove).
func (s *Service) removeGrocery(ctx context.Context, in *groceryIDInput) (*struct{}, error) {
	return s.onList(ctx, func(k kit.ListsKit, list int64) error { return k.Remove(ctx, list, in.ID) })
}

func (s *Service) clearGroceries(ctx context.Context, _ *struct{}) (*struct{}, error) {
	return s.onList(ctx, func(k kit.ListsKit, list int64) error {
		_, err := k.Clear(ctx, list)
		return err
	})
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
