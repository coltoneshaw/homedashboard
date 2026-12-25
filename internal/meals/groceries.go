package meals

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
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

// registerGroceryRoutes wires the list's endpoints. Any enrolled screen reads,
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
		kit.Tells(eventGroceryAdded, ID, "today")), s.addGrocery)
	s.registerFromRecipeRoute(api)
	huma.Register(api, kit.Op("tick-meal-grocery", http.MethodPut, "/meals/groceries/{id}/done", "Tick an item off", "Meals", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("Marks the item got, by the person signed in. 204 when it is ticked already."),
		kit.Tells(eventGroceryTicked, ID, "today")), s.tickGrocery)
	huma.Register(api, kit.Op("untick-meal-grocery", http.MethodDelete, "/meals/groceries/{id}/done", "Put an item back", "Meals", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("Makes a ticked item open again. 409 when another open item has the same name and unit now: it is "+
			"not merged, and the ticked one stays ticked. 204 when it is open already."),
		kit.Tells(eventGroceryUnticked, ID, "today")), s.untickGrocery)
	huma.Register(api, kit.Op("remove-meal-grocery", http.MethodDelete, "/meals/groceries/{id}", "Take an item off the list", "Meals", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("A parent may, and so may the signed-in person who added the item while it is still open. Anyone else, "+
			"a bare wall included, is refused: parent_needed where a parent could step in with a PIN. Each item says "+
			"canRemove for the reader."),
		kit.Tells(eventGroceryRemoved, ID, "today")), s.removeGrocery)
	huma.Register(api, kit.Op("clear-meal-groceries", http.MethodDelete, "/meals/groceries/done", "Clear the ticked items", "Meals", auth.CapParent,
		kit.Status(http.StatusNoContent),
		kit.Describe("Removes every ticked item. Parents only. 204 when there were none."),
		kit.Tells(eventGroceryCleared, ID, "today")), s.clearGroceries)
}

// grocery is one row of grocery_items.
type grocery struct {
	ID       int64
	Name     string
	Milli    *int64
	Unit     string
	Store    string
	Note     string
	RecipeID *int64
	ForDate  *dates.Date
	AddedBy  *int64
	TickedAt *time.Time
	TickedBy *int64
}

// groceryColumns read an item with who added and ticked it only while that
// person is active, so a person who is made inactive is never named.
var groceryColumns = `id, name, quantity_milli, unit, store, note, recipe_id, for_date, ` + activePerson("added_by_id") + ` AS added_by_id, ticked_at, ` + activePerson("ticked_by_id") + ` AS ticked_by_id`

func scanGrocery(row store.Row) (grocery, error) {
	var g grocery
	err := row.Scan(&g.ID, &g.Name, &g.Milli, &g.Unit, &g.Store, &g.Note, &g.RecipeID, &g.ForDate, &g.AddedBy, &g.TickedAt, &g.TickedBy)
	return g, err
}

// listGroceryRows reads the open items, then the ticked ones newer than the
// cut-off.
func listGroceryRows(ctx context.Context, q store.Querier, since time.Time) ([]grocery, error) {
	return store.QueryAll(ctx, q, "groceries", scanGrocery, `
		SELECT `+groceryColumns+` FROM grocery_items
		WHERE ticked_at IS NULL OR ticked_at > $1
		ORDER BY (ticked_at IS NOT NULL), ticked_at DESC NULLS FIRST, created_at, id`, since)
}

func getGrocery(ctx context.Context, q store.Querier, id int64) (grocery, error) {
	return store.QueryOne(ctx, q, "grocery", scanGrocery, `SELECT `+groceryColumns+` FROM grocery_items WHERE id = $1`, id)
}

// mergeGrocery adds an amount to the open item of the same name and unit. With
// two amounts it is their sum; with one, that one (the item's own wins). ErrNotFound
// when there is no such item.
func mergeGrocery(ctx context.Context, q store.Querier, name, unit string, milli *int64) (grocery, error) {
	return store.QueryOne(ctx, q, "merge grocery", scanGrocery, `
		UPDATE grocery_items
		SET quantity_milli = CASE WHEN quantity_milli IS NOT NULL AND $3::bigint IS NOT NULL
		                          THEN LEAST(quantity_milli + $3::bigint, 1000000000) ELSE COALESCE(quantity_milli, $3::bigint) END
		WHERE ticked_at IS NULL AND lower(btrim(name)) = lower($1) AND lower(btrim(unit)) = lower($2)
		RETURNING `+groceryColumns, name, unit, milli)
}

// groceryLockKey names the advisory lock every add to the list takes.
const groceryLockKey = "meals.groceries"

// lockGroceries holds the list's lock until the transaction ends, so adds are
// one at a time: the cap and the merge cannot race.
func lockGroceries(ctx context.Context, tx store.Tx) error {
	return store.Exec(ctx, tx, "lock groceries", `SELECT pg_advisory_xact_lock(hashtext($1))`, groceryLockKey)
}

// insertGrocery adds an item unless the list is full. ErrNotFound when it is.
func insertGrocery(ctx context.Context, q store.Querier, g *grocery, at time.Time) (grocery, error) {
	return store.QueryOne(ctx, q, "insert grocery", scanGrocery, `
		INSERT INTO grocery_items (name, quantity_milli, unit, store, note, recipe_id, for_date, added_by_id, created_at)
		SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9
		WHERE (SELECT count(*) FROM grocery_items WHERE ticked_at IS NULL) < $10
		RETURNING `+groceryColumns, g.Name, g.Milli, g.Unit, g.Store, g.Note, g.RecipeID, g.ForDate, g.AddedBy, at, MaxOpenGroceries)
}

// toGroceryWire builds the wire item.
func toGroceryWire(ctx context.Context, g *grocery) wire.MealGroceryItem {
	w := wire.MealGroceryItem{
		ID: g.ID, Name: g.Name, Unit: g.Unit, Store: g.Store, Note: g.Note, RecipeID: g.RecipeID,
		IsGot: g.TickedAt != nil, TickedBy: g.TickedBy, AddedBy: g.AddedBy, CanRemove: mayRemove(ctx, g),
	}
	if g.Milli != nil {
		w.Quantity = kit.Ptr(amountText(quantity.Quantity(*g.Milli)))
	}
	if g.ForDate != nil {
		w.ForDate = kit.Ptr(g.ForDate.String())
	}
	return w
}

type groceryListOutput struct{ Body wire.MealGroceryList }

func (s *Service) listGroceries(ctx context.Context, _ *struct{}) (*groceryListOutput, error) {
	rows, err := listGroceryRows(ctx, s.deps.DB, s.deps.Clock.Now().Add(-tickedKeep))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &groceryListOutput{Body: wire.MealGroceryList{Items: make([]wire.MealGroceryItem, 0, len(rows))}}
	for i := range rows {
		out.Body.Items = append(out.Body.Items, toGroceryWire(ctx, &rows[i]))
	}
	return out, nil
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
// checks, the merge of one already open, the full list's 409 and who added it.
// Its errors are not yet kit.Fail'd; each caller answers its own way.
func (s *Service) addToList(ctx context.Context, body *wire.AddMealGrocery) (*groceryOutput, error) {
	g, milli, err := s.checkedGrocery(body)
	if err != nil {
		return nil, err
	}
	if actor, ok := kit.Actor(ctx); ok {
		g.AddedBy = &actor
	}
	now := s.deps.Clock.Now()
	// Two adds of one thing can race; the lock inside addOnce orders them, and
	// a conflict that still gets through is a merge, tried once more.
	var out *groceryOutput
	for attempt := range 2 {
		out, err = s.addOnce(ctx, &g, milli, now)
		if !errors.Is(err, store.ErrConflict) || attempt == 1 {
			break
		}
	}
	err = kit.When(err, store.ErrConflict, "That is already on the list.")
	if err != nil {
		return nil, err
	}
	return out, nil
}

// addOnce is one add in one transaction. The list's lock comes first, so the
// merge, the count of open items and the insert see the same list.
func (s *Service) addOnce(ctx context.Context, g *grocery, milli *int64, now time.Time) (*groceryOutput, error) {
	var out *groceryOutput
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockGroceries(ctx, tx); err != nil {
			return err
		}
		// Anything ticked and past its keeping time goes with the next add.
		if err := store.Exec(ctx, tx, "drop old ticked groceries",
			`DELETE FROM grocery_items WHERE ticked_at IS NOT NULL AND ticked_at <= $1`, now.Add(-tickedKeep)); err != nil {
			return err
		}
		merged, err := mergeGrocery(ctx, tx, g.Name, g.Unit, milli)
		if err == nil {
			out = &groceryOutput{Status: http.StatusOK, Body: toGroceryWire(ctx, &merged)}
			return nil
		}
		if !errors.Is(err, store.ErrNotFound) {
			return err
		}
		made, err := insertGrocery(ctx, tx, g, now)
		if errors.Is(err, store.ErrNotFound) {
			return kit.Refuse("The list is full.")
		}
		if err != nil {
			return err
		}
		out = &groceryOutput{Status: http.StatusCreated, Body: toGroceryWire(ctx, &made)}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// checkedGrocery reads a body into an item and its amount in thousandths.
func (s *Service) checkedGrocery(b *wire.AddMealGrocery) (grocery, *int64, error) {
	g := grocery{
		Name: kit.PlainText(b.Name), Unit: kit.PlainText(b.Unit),
		Store: kit.PlainText(b.Store), Note: kit.PlainText(b.Note),
	}
	if g.Name == "" {
		return g, nil, kit.Invalid("Give the item a name.")
	}
	var milli *int64
	if b.Quantity != nil && strings.TrimSpace(*b.Quantity) != "" {
		q, err := quantity.Parse(strings.TrimSpace(*b.Quantity))
		if err != nil || q <= 0 || q > maxQuantity {
			return g, nil, kit.Invalid("The amount must be a number above 0 with at most three decimal places.")
		}
		milli = kit.Ptr(q.Reveal())
		g.Milli = milli
	}
	if b.ForDate != nil {
		d, err := kit.ParseDate("forDate", *b.ForDate)
		if err != nil {
			return g, nil, err
		}
		g.ForDate = &d
	}
	return g, milli, nil
}

type groceryIDInput struct {
	ID int64 `path:"id" minimum:"1"`
}

func (s *Service) tickGrocery(ctx context.Context, in *groceryIDInput) (*struct{}, error) {
	var by *int64
	if actor, ok := kit.Actor(ctx); ok {
		by = &actor
	}
	// An item already ticked keeps who ticked it and when.
	err := store.ExecOne(ctx, s.deps.DB, "tick grocery", `
		UPDATE grocery_items SET ticked_at = COALESCE(ticked_at, $2), ticked_by_id = CASE WHEN ticked_at IS NULL THEN $3 ELSE ticked_by_id END
		WHERE id = $1`, in.ID, s.deps.Clock.Now(), by)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) untickGrocery(ctx context.Context, in *groceryIDInput) (*struct{}, error) {
	// An item put back is open again, so it counts against the cap like an
	// add, under the same lock.
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockGroceries(ctx, tx); err != nil {
			return err
		}
		g, err := getGrocery(ctx, tx, in.ID)
		if err != nil {
			return err
		}
		if g.TickedAt != nil {
			open, err := store.QueryOne(ctx, tx, "count open groceries", store.Value[int],
				`SELECT count(*) FROM grocery_items WHERE ticked_at IS NULL`)
			if err != nil {
				return err
			}
			if open >= MaxOpenGroceries {
				return kit.Refuse("The list is full.")
			}
		}
		return store.ExecOne(ctx, tx, "untick grocery",
			`UPDATE grocery_items SET ticked_at = NULL, ticked_by_id = NULL WHERE id = $1`, in.ID)
	})
	err = kit.When(err, store.ErrConflict, "That is already on the list.")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// mayRemove is whether the reader may take the item off: a parent, or the
// signed-in person who added it while it is open.
func mayRemove(ctx context.Context, g *grocery) bool {
	if auth.From(ctx).Parent() {
		return true
	}
	actor, ok := kit.Actor(ctx)
	return ok && g.AddedBy != nil && *g.AddedBy == actor && g.TickedAt == nil
}

func (s *Service) removeGrocery(ctx context.Context, in *groceryIDInput) (*struct{}, error) {
	g, err := getGrocery(ctx, s.deps.DB, in.ID)
	if err == nil && !mayRemove(ctx, &g) {
		err = kit.NeedsParent()
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err = store.ExecOne(ctx, s.deps.DB, "remove grocery", `DELETE FROM grocery_items WHERE id = $1`, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

func (s *Service) clearGroceries(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := store.Exec(ctx, s.deps.DB, "clear groceries", `DELETE FROM grocery_items WHERE ticked_at IS NOT NULL`); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

// toBuyBetween is what each day from one date to another still needs from the
// store: its open items, counted, and the first by creation.
func toBuyBetween(ctx context.Context, q store.Querier, from, to dates.Date) (map[dates.Date]wire.MealToBuy, error) {
	type row struct {
		On   dates.Date
		Name string
	}
	rows, err := store.QueryAll(ctx, q, "to buy", func(r store.Row) (row, error) {
		var x row
		return x, r.Scan(&x.On, &x.Name)
	}, `
		SELECT for_date, name FROM grocery_items
		WHERE ticked_at IS NULL AND for_date BETWEEN $1 AND $2
		ORDER BY for_date, created_at, id`, from, to)
	if err != nil {
		return nil, err
	}
	out := make(map[dates.Date]wire.MealToBuy)
	for _, r := range rows {
		b := out[r.On]
		if b.Count == 0 {
			b.FirstName = r.Name
		}
		b.Count++
		out[r.On] = b
	}
	return out, nil
}
