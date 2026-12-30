package store

import (
	"context"
	"errors"
	"slices"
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
	// Schedule is when the tile shows, or nil for always.
	Schedule *Schedule
	// ShowWhen is the number the tile shows by, or nil for a tile that
	// does not depend on one.
	ShowWhen *ShowWhen
	// StartsRow is a tile that begins a row. It means nothing on the first
	// tile, and BoardPut keeps it false there.
	StartsRow bool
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
	Grid *BoardGrid
	// Schedule is when the whole board shows, or nil for always.
	Schedule  *Schedule
	UpdatedAt time.Time
}

func scanBoardHead(row Row) (Board, error) {
	var b Board
	var across, down *int
	var sched []byte
	if err := row.Scan(&b.UpdatedAt, &across, &down, &sched); err != nil {
		return Board{}, err
	}
	var err error
	if b.Schedule, err = decodeSchedule(sched); err != nil {
		return Board{}, err
	}
	if across != nil && down != nil {
		b.Grid = &BoardGrid{Across: *across, Down: *down}
	}
	return b, nil
}

func scanBoardItem(row Row) (BoardItem, error) {
	var it BoardItem
	var sched, showWhen []byte
	if err := row.Scan(&it.ID, &it.Widget, &it.Cols, &it.Rows, &it.Settings, &sched, &showWhen, &it.StartsRow); err != nil {
		return it, err
	}
	var err error
	if it.Schedule, err = decodeSchedule(sched); err != nil {
		return it, err
	}
	it.ShowWhen, err = decodeShowWhen(showWhen)
	return it, err
}

// BoardGet returns a board's arrangement, or ErrNotFound for a board nobody
// has arranged.
func (db *DB) BoardGet(ctx context.Context, key string) (Board, error) {
	return boardGet(ctx, db, key)
}

func boardGet(ctx context.Context, q Querier, key string) (Board, error) {
	b, err := QueryOne(ctx, q, "get board", scanBoardHead,
		`SELECT updated_at, grid_across, grid_down, schedule FROM boards WHERE key = $1`, key)
	if err != nil {
		return Board{}, err
	}
	items, err := QueryAll(ctx, q, "list board items", scanBoardItem, `
		SELECT item_id, widget, cols, rows, settings, schedule, show_when, starts_row
		FROM board_items WHERE board_key = $1 ORDER BY position`, key)
	if err != nil {
		return Board{}, err
	}
	b.Key, b.Items = key, items
	return b, nil
}

// BoardGetTx is BoardGet inside tx.
func BoardGetTx(ctx context.Context, tx Tx, key string) (Board, error) {
	return boardGet(ctx, tx, key)
}

// BoardPut replaces a board's arrangement with items, in the order given,
// its grid with grid (nil for none) and its schedule with schedule (nil for
// always shown). Two items with one id are a conflict; a schedule that
// ValidateSchedules refuses is ErrBadSchedule.
func (db *DB) BoardPut(ctx context.Context, key string, items []BoardItem, grid *BoardGrid, schedule *Schedule) (Board, error) {
	b, _, err := db.BoardChange(ctx, key, func(*Board) (*Board, error) {
		return &Board{Items: items, Grid: grid, Schedule: schedule}, nil
	})
	return b, err
}

// BoardChange reads a board and writes what change makes of it, in one
// transaction that holds the board's lock, so two writers of one board take
// turns and neither writes over what the other saved without having read
// it. change is handed the stored board, or nil when nobody has arranged
// it, and returns the arrangement to keep (its Items, Grid and Schedule),
// or nil to forget the board. It answers the board as written and whether
// it was kept; a schedule that ValidateSchedules refuses is ErrBadSchedule,
// and an error from change is returned as it is.
func (db *DB) BoardChange(ctx context.Context, key string, change func(stored *Board) (*Board, error)) (Board, bool, error) {
	var out Board
	kept := false
	err := db.InTx(ctx, func(tx Tx) error {
		if err := Exec(ctx, tx, "lock board", `SELECT pg_advisory_xact_lock(hashtext($1))`, "board:"+key); err != nil {
			return err
		}
		var stored *Board
		b, err := boardGet(ctx, tx, key)
		switch {
		case err == nil:
			stored = &b
		case !errors.Is(err, ErrNotFound):
			return err
		}
		next, err := change(stored)
		if err != nil {
			return err
		}
		if next == nil {
			if stored == nil {
				return nil
			}
			return Exec(ctx, tx, "delete board", `DELETE FROM boards WHERE key = $1`, key)
		}
		out, err = db.boardPutTx(ctx, tx, key, next.Items, next.Grid, next.Schedule)
		kept = err == nil
		return err
	})
	if err != nil {
		return Board{}, false, err
	}
	return out, kept, nil
}

func (db *DB) boardPutTx(ctx context.Context, tx Tx, key string, items []BoardItem, grid *BoardGrid, schedule *Schedule) (Board, error) {
	if err := ValidateSchedules(schedule, items); err != nil {
		return Board{}, err
	}
	boardSched, err := encodeSchedule(schedule)
	if err != nil {
		return Board{}, err
	}
	if len(items) > 0 && items[0].StartsRow {
		// A row start on the first tile means nothing: save it as false.
		items = slices.Clone(items)
		items[0].StartsRow = false
	}
	b := Board{Key: key, Items: items, Grid: grid, Schedule: schedule}
	var across, down *int
	if grid != nil {
		across, down = &grid.Across, &grid.Down
	}
	if b.Items == nil {
		b.Items = []BoardItem{}
	}
	b.UpdatedAt, err = QueryOne(ctx, tx, "put board", Value[time.Time], `
		INSERT INTO boards (key, updated_at, grid_across, grid_down, schedule) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (key) DO UPDATE SET updated_at = EXCLUDED.updated_at,
			grid_across = EXCLUDED.grid_across, grid_down = EXCLUDED.grid_down,
			schedule = EXCLUDED.schedule
		RETURNING updated_at`, key, db.Now(), across, down, boardSched)
	if err != nil {
		return Board{}, err
	}
	if err := Exec(ctx, tx, "clear board items", `DELETE FROM board_items WHERE board_key = $1`, key); err != nil {
		return Board{}, err
	}
	for i, it := range items {
		sched, err := encodeSchedule(it.Schedule)
		if err != nil {
			return Board{}, err
		}
		showWhen, err := encodeShowWhen(it.ShowWhen)
		if err != nil {
			return Board{}, err
		}
		err = Exec(ctx, tx, "put board item", `
			INSERT INTO board_items (board_key, position, item_id, widget, cols, rows, settings, schedule, show_when, starts_row)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			key, i, it.ID, it.Widget, it.Cols, it.Rows, it.Settings, sched, showWhen, it.StartsRow)
		if err != nil {
			return Board{}, err
		}
	}
	return b, nil
}

// BoardDelete forgets a board's arrangement, so its screen shows its starting
// layout again. ErrNotFound when it was never arranged.
func (db *DB) BoardDelete(ctx context.Context, key string) error {
	return ExecOne(ctx, db, "delete board", `DELETE FROM boards WHERE key = $1`, key)
}

// BoardTile is one tile and the board it is on.
type BoardTile struct {
	Board string
	BoardItem
}

// BoardTiles lists every tile of every board, for what counts them: which
// widget and which settings, in no order that matters.
func (db *DB) BoardTiles(ctx context.Context) ([]BoardTile, error) {
	return QueryAll(ctx, db, "list every board tile", func(row Row) (BoardTile, error) {
		var t BoardTile
		err := row.Scan(&t.Board, &t.ID, &t.Widget, &t.Settings)
		return t, err
	}, `SELECT board_key, item_id, widget, settings FROM board_items ORDER BY board_key, position`)
}
