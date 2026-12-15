package store

import (
	"context"
	"fmt"
	"time"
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

// BoardGet returns a board's arrangement, or ErrNotFound for a board nobody
// has arranged.
func (db *DB) BoardGet(ctx context.Context, key string) (Board, error) {
	b := Board{Key: key, Items: []BoardItem{}}
	err := db.pool.QueryRow(ctx, `SELECT updated_at FROM boards WHERE key = $1`, key).Scan(&b.UpdatedAt)
	if err != nil {
		return Board{}, fmt.Errorf("store: get board: %w", pgErr(err))
	}
	rows, err := db.pool.Query(ctx, `
		SELECT item_id, widget, cols, rows, settings
		FROM board_items WHERE board_key = $1 ORDER BY position`, key)
	if err != nil {
		return Board{}, fmt.Errorf("store: list board items: %w", pgErr(err))
	}
	defer rows.Close()
	for rows.Next() {
		var it BoardItem
		if err := rows.Scan(&it.ID, &it.Widget, &it.Cols, &it.Rows, &it.Settings); err != nil {
			return Board{}, fmt.Errorf("store: scan board item: %w", pgErr(err))
		}
		b.Items = append(b.Items, it)
	}
	if err := rows.Err(); err != nil {
		return Board{}, fmt.Errorf("store: list board items: %w", pgErr(err))
	}
	return b, nil
}

// BoardPut replaces a board's arrangement with items, in the order given.
// Two items with one id are a conflict.
func (db *DB) BoardPut(ctx context.Context, key string, items []BoardItem) (Board, error) {
	b := Board{Key: key, Items: items}
	if b.Items == nil {
		b.Items = []BoardItem{}
	}
	err := db.InTx(ctx, func(tx Tx) error {
		err := tx.tx.QueryRow(ctx, `
			INSERT INTO boards (key, updated_at) VALUES ($1, $2)
			ON CONFLICT (key) DO UPDATE SET updated_at = EXCLUDED.updated_at
			RETURNING updated_at`, key, db.now()).Scan(&b.UpdatedAt)
		if err != nil {
			return fmt.Errorf("store: put board: %w", pgErr(err))
		}
		if _, err := tx.tx.Exec(ctx, `DELETE FROM board_items WHERE board_key = $1`, key); err != nil {
			return fmt.Errorf("store: clear board items: %w", pgErr(err))
		}
		for i, it := range items {
			_, err := tx.tx.Exec(ctx, `
				INSERT INTO board_items (board_key, position, item_id, widget, cols, rows, settings)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				key, i, it.ID, it.Widget, it.Cols, it.Rows, it.Settings)
			if err != nil {
				return fmt.Errorf("store: put board item: %w", pgErr(err))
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
	tag, err := db.pool.Exec(ctx, `DELETE FROM boards WHERE key = $1`, key)
	if err != nil {
		return fmt.Errorf("store: delete board: %w", pgErr(err))
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("store: delete board: %w", ErrNotFound)
	}
	return nil
}
