package store

import (
	"context"
)

// Pillar is one of the areas of family life that goals hang from. The three
// rows come from the migration; a parent may reword them.
type Pillar struct {
	ID          int64
	Key         string
	Name        string
	LongName    string
	Description string
	SortOrder   int
}

const pillarColumns = `id, key, name, long_name, description, sort_order`

func scanPillar(row Row) (Pillar, error) {
	var p Pillar
	err := row.Scan(&p.ID, &p.Key, &p.Name, &p.LongName, &p.Description, &p.SortOrder)
	return p, err
}

// PillarList returns the pillars in sort order.
func (db *DB) PillarList(ctx context.Context) ([]Pillar, error) {
	return QueryAll(ctx, db, "list pillars", scanPillar,
		`SELECT `+pillarColumns+` FROM pillars ORDER BY sort_order, id`)
}
