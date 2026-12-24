package example

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// plantRow is a plant as the table keeps it. owner 0 is the family.
type plantRow struct {
	name      string
	wateredAt time.Time
	owner     int64
}

const plantColumns = `name, watered_at, coalesce(owner_id, 0)`

func scanPlant(row store.Row) (plantRow, error) {
	var p plantRow
	err := row.Scan(&p.name, &p.wateredAt, &p.owner)
	return p, err
}

// stockPlants takes stock: the three starting plants are there, watered at
// the given time and looked after by the family. Plants a parent added stay
// as they are. Two copies starting together do the same thing twice.
func stockPlants(ctx context.Context, q store.Querier, at time.Time) error {
	return store.Exec(ctx, q, "stock the example plants", `
INSERT INTO example_plants (name, watered_at) SELECT name, $1 FROM unnest(ARRAY['Fern', 'Basil', 'Fig']) AS name
ON CONFLICT (name) DO UPDATE SET watered_at = EXCLUDED.watered_at, owner_id = NULL`, at)
}

// listPlants is every plant, by name.
func listPlants(ctx context.Context, q store.Querier) ([]plantRow, error) {
	return store.QueryAll(ctx, q, "list example plants", scanPlant,
		`SELECT `+plantColumns+` FROM example_plants ORDER BY name`)
}

// getPlant is one plant, or store.ErrNotFound.
func getPlant(ctx context.Context, q store.Querier, name string) (plantRow, error) {
	return store.QueryOne(ctx, q, "get an example plant", scanPlant,
		`SELECT `+plantColumns+` FROM example_plants WHERE name = $1`, name)
}

// insertPlant adds a plant, and says whether the name was free.
func insertPlant(ctx context.Context, q store.Querier, name string, at time.Time) (bool, error) {
	n, err := store.ExecCount(ctx, q, "add an example plant",
		`INSERT INTO example_plants (name, watered_at) VALUES ($1, $2) ON CONFLICT (name) DO NOTHING`, name, at)
	return n == 1, err
}

// setPlantOwner says who looks after a plant; 0 is the family.
func setPlantOwner(ctx context.Context, q store.Querier, name string, owner int64) error {
	return store.ExecOne(ctx, q, "set an example plant's owner",
		`UPDATE example_plants SET owner_id = NULLIF($2, 0) WHERE name = $1`, name, owner)
}

// recordWatering sets when a plant was last watered and adds the day to the
// days it was watered on, a second watering on one day being one day. A
// plant that is not there is store.ErrNotFound.
func recordWatering(ctx context.Context, db *store.DB, name string, at time.Time, on dates.Date) error {
	return db.InTx(ctx, func(tx store.Tx) error {
		if err := store.ExecOne(ctx, tx, "water an example plant",
			`UPDATE example_plants SET watered_at = $2 WHERE name = $1`, name, at); err != nil {
			return fmt.Errorf("example: plant %q: %w", name, err)
		}
		return store.Exec(ctx, tx, "keep the day of a watering",
			`INSERT INTO example_waterings (plant, day) VALUES ($1, $2) ON CONFLICT DO NOTHING`, name, on.String())
	})
}

// wateredDays is the days a plant was watered on, in order.
func wateredDays(ctx context.Context, q store.Querier, name string) ([]dates.Date, error) {
	texts, err := store.QueryAll(ctx, q, "list the days an example plant was watered", store.Value[string],
		`SELECT to_char(day, 'YYYY-MM-DD') FROM example_waterings WHERE plant = $1 ORDER BY day`, name)
	if err != nil {
		return nil, err
	}
	out := make([]dates.Date, 0, len(texts))
	for _, t := range texts {
		d, err := dates.Parse(t)
		if err != nil {
			return nil, fmt.Errorf("example: a watering day: %w", err)
		}
		out = append(out, d)
	}
	return out, nil
}
