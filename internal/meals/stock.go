package meals

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// MaxStockCount is the most of one thing the house holds.
const MaxStockCount = 999

// The events a stock write tells.
const (
	eventStockAdded   = "meals.stock.added"
	eventStockCounted = "meals.stock.counted"
)

// registerStockRoutes wires the stock's endpoints. Stock is the family's and
// the recipe sync never touches it, so anyone at an enrolled screen reads and
// counts it, a kid included.
func (s *Service) registerStockRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-meal-stock", http.MethodGet, "/meals/stock", "What is in the house", "Meals", auth.CapWall,
		kit.Describe("Everything in stock, by name. A row is never at zero: it goes when it reaches it.")), s.listStock)
	huma.Register(api, kit.Op("add-meal-stock", http.MethodPost, "/meals/stock", "Add to the stock", "Meals", auth.CapWall,
		kit.Status(http.StatusCreated),
		kit.Describe("Answers 201 with the new row. A name that is there already (case and the space around it ignored) "+
			"gains this count, up to 999, and answers 200 with that row; its place and ready-dinner flag stay as they were. "+
			"place is Freezer, count 1 and isMeal false when left out."),
		kit.Tells(eventStockAdded, ID)), s.addStock)
	huma.Register(api, kit.Op("count-meal-stock", http.MethodPut, "/meals/stock/{id}/count", "Count stock up or down", "Meals", auth.CapWall,
		kit.Describe("Adds by (up to 999 in all) or, below 0, takes it. Answers 200 with the row. When the count reaches "+
			"zero or below the row is deleted and the answer is the row with count 0; it is gone from the next read. "+
			"Two takes at once of the last one: the first answers count 0, the second 404. by 0 is 422."),
		kit.Tells(eventStockCounted, ID)), s.countStock)
}

// stockRow is one row of meal_stock.
type stockRow struct {
	ID     int64
	Name   string
	Place  string
	Count  int
	IsMeal bool
}

const stockColumns = `id, name, place, count, is_meal`

func scanStock(row store.Row) (stockRow, error) {
	var r stockRow
	err := row.Scan(&r.ID, &r.Name, &r.Place, &r.Count, &r.IsMeal)
	return r, err
}

func toStockWire(r *stockRow) wire.MealStockItem {
	return wire.MealStockItem{ID: r.ID, Name: r.Name, Place: r.Place, Count: r.Count, IsMeal: r.IsMeal}
}

type stockListOutput struct{ Body wire.MealStockList }

func (s *Service) listStock(ctx context.Context, _ *struct{}) (*stockListOutput, error) {
	rows, err := store.QueryAll(ctx, s.deps.DB, "stock", scanStock,
		`SELECT `+stockColumns+` FROM meal_stock ORDER BY lower(btrim(name)), id`)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &stockListOutput{Body: wire.MealStockList{Items: make([]wire.MealStockItem, 0, len(rows))}}
	for i := range rows {
		out.Body.Items = append(out.Body.Items, toStockWire(&rows[i]))
	}
	return out, nil
}

type addStockInput struct{ Body wire.AddMealStock }

type stockOutput struct {
	Status int `json:"-"`
	Body   wire.MealStockItem
}

func (s *Service) addStock(ctx context.Context, in *addStockInput) (*stockOutput, error) {
	b := &in.Body
	name := strings.TrimSpace(b.Name)
	if name == "" {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Give it a name."))
	}
	place, count := b.Place, b.Count
	if place == "" {
		place = "Freezer"
	}
	if count == 0 {
		count = 1
	}
	now := s.deps.Clock.Now()
	// One statement: a new name is inserted, a name there is added to. xmax is
	// 0 only on a row this statement inserted. Two adds at once of one name
	// queue on the unique index and both count.
	type made struct {
		row     stockRow
		created bool
	}
	got, err := store.QueryOne(ctx, s.deps.DB, "add stock", func(r store.Row) (made, error) {
		var m made
		err := r.Scan(&m.row.ID, &m.row.Name, &m.row.Place, &m.row.Count, &m.row.IsMeal, &m.created)
		return m, err
	}, `
		INSERT INTO meal_stock (name, place, count, is_meal, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)
		ON CONFLICT (lower(btrim(name))) DO UPDATE
		SET count = LEAST(meal_stock.count + EXCLUDED.count, $6), updated_at = EXCLUDED.updated_at
		RETURNING `+stockColumns+`, (xmax = 0)`, name, place, count, b.IsMeal, now, MaxStockCount)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	status := http.StatusOK
	if got.created {
		status = http.StatusCreated
	}
	return &stockOutput{Status: status, Body: toStockWire(&got.row)}, nil
}

type countStockInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body wire.CountMealStock
}

func (s *Service) countStock(ctx context.Context, in *countStockInput) (*stockOutput, error) {
	if in.Body.By == 0 {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid("Count up or down by at least one."))
	}
	var out wire.MealStockItem
	// The row is locked first, so two takes at once of the last one run one
	// after the other: the first deletes it, the second finds nothing (404).
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		row, err := store.QueryOne(ctx, tx, "lock stock", scanStock,
			`SELECT `+stockColumns+` FROM meal_stock WHERE id = $1 FOR UPDATE`, in.ID)
		if err != nil {
			return err
		}
		left := row.Count + in.Body.By
		if left <= 0 {
			if err := store.ExecOne(ctx, tx, "delete stock", `DELETE FROM meal_stock WHERE id = $1`, in.ID); err != nil {
				return err
			}
			row.Count = 0
			out = toStockWire(&row)
			return nil
		}
		row, err = store.QueryOne(ctx, tx, "count stock", scanStock,
			`UPDATE meal_stock SET count = $2, updated_at = $3 WHERE id = $1 RETURNING `+stockColumns,
			in.ID, min(left, MaxStockCount), s.deps.Clock.Now())
		out = toStockWire(&row)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &stockOutput{Status: http.StatusOK, Body: out}, nil
}

// seedStock puts a few things in the house: ready dinners in the freezer and
// a few staples. Left alone when there is anything in stock.
func seedStock(ctx context.Context, env *seed.Env) error {
	n, err := store.QueryOne(ctx, env.DB, "count stock", store.Value[int], `SELECT count(*) FROM meal_stock`)
	if err != nil || n > 0 {
		return err
	}
	for _, it := range []struct {
		name, place string
		count       int
		isMeal      bool
	}{
		{"Lasagna", "Freezer", 2, true},
		{"Chicken soup", "Freezer", 3, true},
		{"Pizza", "Freezer", 1, true},
		{"Eggs", "Fridge", 12, false},
		{"Rice", "Pantry", 2, false},
	} {
		if err := store.Exec(ctx, env.DB, "seed stock", `
			INSERT INTO meal_stock (name, place, count, is_meal, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $5)`,
			it.name, it.place, it.count, it.isMeal, env.Clock.Now()); err != nil {
			return err
		}
	}
	return nil
}
