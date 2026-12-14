package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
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

// PillarParams is what a parent may change on a pillar.
type PillarParams struct {
	Name        string
	LongName    string
	Description string
}

const pillarColumns = `id, key, name, long_name, description, sort_order`

func scanPillar(row pgx.Row) (Pillar, error) {
	var p Pillar
	err := row.Scan(&p.ID, &p.Key, &p.Name, &p.LongName, &p.Description, &p.SortOrder)
	return p, err
}

// PillarList returns the pillars in sort order.
func (db *DB) PillarList(ctx context.Context) ([]Pillar, error) {
	rows, err := db.pool.Query(ctx, `SELECT `+pillarColumns+` FROM pillars ORDER BY sort_order, id`)
	if err != nil {
		return nil, fmt.Errorf("store: list pillars: %w", pgErr(err))
	}
	pillars, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Pillar, error) { return scanPillar(row) })
	if err != nil {
		return nil, fmt.Errorf("store: list pillars: %w", pgErr(err))
	}
	return pillars, nil
}

// PillarGet returns one pillar.
func (db *DB) PillarGet(ctx context.Context, id int64) (Pillar, error) {
	p, err := scanPillar(db.pool.QueryRow(ctx, `SELECT `+pillarColumns+` FROM pillars WHERE id = $1`, id))
	if err != nil {
		return Pillar{}, fmt.Errorf("store: get pillar %d: %w", id, pgErr(err))
	}
	return p, nil
}

// PillarUpdate rewords a pillar. Its key and order never change.
func (db *DB) PillarUpdate(ctx context.Context, id int64, p PillarParams) (Pillar, error) {
	pillar, err := scanPillar(db.pool.QueryRow(ctx, `
		UPDATE pillars SET name = $2, long_name = $3, description = $4
		WHERE id = $1
		RETURNING `+pillarColumns, id, p.Name, p.LongName, p.Description))
	if err != nil {
		return Pillar{}, fmt.Errorf("store: update pillar %d: %w", id, pgErr(err))
	}
	return pillar, nil
}
