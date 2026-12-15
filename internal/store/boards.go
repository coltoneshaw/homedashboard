package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// BoardItem is one tile on a board.
type BoardItem struct {
	// ID names the tile on its board.
	ID string
	// Widget is the id of the widget that draws it: "goals.goal".
	Widget string
	// Cols and Rows are its shape in cells.
	Cols int
	Rows int
	// Settings is the widget's own JSON for this tile, or nil.
	Settings []byte
}

// Board is one dashboard as the family arranged it: its tiles in order.
type Board struct {
	Key       string
	Items     []BoardItem
	UpdatedAt time.Time
}

func scanBoardItem(row pgx.Row) (BoardItem, error) {
	var it BoardItem
	err := row.Scan(&it.ID, &it.Widget, &it.Cols, &it.Rows, &it.Settings)
	return it, err
}

// BoardGet returns a board's arrangement, or ErrNotFound for a board nobody
// has arranged.
func (db *DB) BoardGet(ctx context.Context, key string) (Board, error) {
	updatedAt, err := queryOne(ctx, db.pool, "get board", scanValue[time.Time],
		`SELECT updated_at FROM boards WHERE key = $1`, key)
	if err != nil {
		return Board{}, err
	}
	items, err := queryAll(ctx, db.pool, "list board items", scanBoardItem, `
		SELECT item_id, widget, cols, rows, settings
		FROM board_items WHERE board_key = $1 ORDER BY position`, key)
	if err != nil {
		return Board{}, err
	}
	return Board{Key: key, Items: items, UpdatedAt: updatedAt}, nil
}

// BoardPut replaces a board's arrangement with items, in the order given.
// Two items with one id are a conflict.
func (db *DB) BoardPut(ctx context.Context, key string, items []BoardItem) (Board, error) {
	b := Board{Key: key, Items: items}
	if b.Items == nil {
		b.Items = []BoardItem{}
	}
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		b.UpdatedAt, err = queryOne(ctx, tx.tx, "put board", scanValue[time.Time], `
			INSERT INTO boards (key, updated_at) VALUES ($1, $2)
			ON CONFLICT (key) DO UPDATE SET updated_at = EXCLUDED.updated_at
			RETURNING updated_at`, key, db.now())
		if err != nil {
			return err
		}
		err = exec(ctx, tx.tx, "clear board items", `DELETE FROM board_items WHERE board_key = $1`, key)
		if err != nil {
			return err
		}
		for i, it := range items {
			err := exec(ctx, tx.tx, "put board item", `
				INSERT INTO board_items (board_key, position, item_id, widget, cols, rows, settings)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				key, i, it.ID, it.Widget, it.Cols, it.Rows, it.Settings)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Board{}, err
	}
	return b, nil
}

// BoardDelete forgets a board's arrangement, so its screen shows its starting
// layout again. ErrNotFound when it was never arranged.
func (db *DB) BoardDelete(ctx context.Context, key string) error {
	return execOne(ctx, db.pool, "delete board", `DELETE FROM boards WHERE key = $1`, key)
}
