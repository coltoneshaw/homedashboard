package store

import (
	"context"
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

// BoardGrid is how many square cells a board has across the screen and down it.
type BoardGrid struct {
	Across int
	Down   int
}

// Board is one dashboard as the family arranged it: its tiles in order.
type Board struct {
	Key   string
	Items []BoardItem
	// Grid is the board's grid of squares, or nil for a board whose rows
	// share the height of the screen.
	Grid      *BoardGrid
	UpdatedAt time.Time
}

func scanBoardHead(row Row) (Board, error) {
	var b Board
	var across, down *int
	if err := row.Scan(&b.UpdatedAt, &across, &down); err != nil {
		return Board{}, err
	}
	if across != nil && down != nil {
		b.Grid = &BoardGrid{Across: *across, Down: *down}
	}
	return b, nil
}

func scanBoardItem(row Row) (BoardItem, error) {
	var it BoardItem
	err := row.Scan(&it.ID, &it.Widget, &it.Cols, &it.Rows, &it.Settings)
	return it, err
}

// BoardGet returns a board's arrangement, or ErrNotFound for a board nobody
// has arranged.
func (db *DB) BoardGet(ctx context.Context, key string) (Board, error) {
	b, err := QueryOne(ctx, db, "get board", scanBoardHead,
		`SELECT updated_at, grid_across, grid_down FROM boards WHERE key = $1`, key)
	if err != nil {
		return Board{}, err
	}
	items, err := QueryAll(ctx, db, "list board items", scanBoardItem, `
		SELECT item_id, widget, cols, rows, settings
		FROM board_items WHERE board_key = $1 ORDER BY position`, key)
	if err != nil {
		return Board{}, err
	}
	b.Key, b.Items = key, items
	return b, nil
}

// BoardPut replaces a board's arrangement with items, in the order given,
// and its grid with grid (nil for none). Two items with one id are a conflict.
func (db *DB) BoardPut(ctx context.Context, key string, items []BoardItem, grid *BoardGrid) (Board, error) {
	b := Board{Key: key, Items: items, Grid: grid}
	var across, down *int
	if grid != nil {
		across, down = &grid.Across, &grid.Down
	}
	if b.Items == nil {
		b.Items = []BoardItem{}
	}
	err := db.InTx(ctx, func(tx Tx) error {
		var err error
		b.UpdatedAt, err = QueryOne(ctx, tx, "put board", Value[time.Time], `
			INSERT INTO boards (key, updated_at, grid_across, grid_down) VALUES ($1, $2, $3, $4)
			ON CONFLICT (key) DO UPDATE SET updated_at = EXCLUDED.updated_at,
				grid_across = EXCLUDED.grid_across, grid_down = EXCLUDED.grid_down
			RETURNING updated_at`, key, db.Now(), across, down)
		if err != nil {
			return err
		}
		err = Exec(ctx, tx, "clear board items", `DELETE FROM board_items WHERE board_key = $1`, key)
		if err != nil {
			return err
		}
		for i, it := range items {
			err := Exec(ctx, tx, "put board item", `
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
	return ExecOne(ctx, db, "delete board", `DELETE FROM boards WHERE key = $1`, key)
}
