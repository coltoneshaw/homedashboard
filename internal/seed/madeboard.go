package seed

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// KitchenBoardKey is the key of the made board the seed leaves, as the
// product keys a board named "Kitchen".
const KitchenBoardKey = "kitchen"

// HallBoardKey is the key of the second made board the seed leaves, by the
// door, for the week's chores, workouts and goals.
const HallBoardKey = "hall"

// seedKitchenBoard makes one board a parent made, shown to the whole family,
// with an arrangement saved through the board store as PUT /boards/{key}
// saves one: a grid of 6 across by 3 down holding five tiles of mixed sizes
// that add up to more than the 18 squares of one page, so the last tile
// lands on a second. Every widget is one the server lists, at a size its
// manifest allows (docs/catalogue.json). Each tile is named by its widget's
// id, as a widget placed once is: the screen leaves off any other.
func seedKitchenBoard(ctx context.Context, env *Env) error {
	const thing = "board." + KitchenBoardKey // the visibility thing of a made board
	if _, err := env.DB.MadeBoardCreate(ctx, KitchenBoardKey, "Kitchen", env.P("Alex"), thing, true); err != nil {
		return fmt.Errorf("seed: made board: %w", err)
	}
	tile := func(id, widget string, cols, rows int) store.BoardItem {
		return store.BoardItem{ID: id, Widget: widget, Cols: cols, Rows: rows}
	}
	items := []store.BoardItem{
		tile("today.plan", "today.plan", 2, 3),
		tile("calendar.week", "calendar.week", 4, 1),
		tile("meals.tonight", "meals.tonight", 2, 2),
		tile("chores.grabs", "chores.grabs", 1, 2),
		tile("money.budget", "money.budget", 2, 2),
	}
	if _, err := env.DB.BoardPut(ctx, KitchenBoardKey, items, &store.BoardGrid{Across: 6, Down: 3}, nil); err != nil {
		return fmt.Errorf("seed: made board arrangement: %w", err)
	}
	return seedHallBoard(ctx, env, tile)
}

// seedHallBoard makes a second board, which Jo made, shown to the whole
// family: one page of the week. Like Kitchen, every tile is a widget the
// server lists, at a size its manifest allows, named by its widget's id.
func seedHallBoard(ctx context.Context, env *Env, tile func(id, widget string, cols, rows int) store.BoardItem) error {
	const thing = "board." + HallBoardKey
	if _, err := env.DB.MadeBoardCreate(ctx, HallBoardKey, "Hall", env.P("Jo"), thing, true); err != nil {
		return fmt.Errorf("seed: hall board: %w", err)
	}
	items := []store.BoardItem{
		tile("fitness.week", "fitness.week", 4, 1),
		tile("chores.race", "chores.race", 2, 1),
		tile("chores.week", "chores.week", 2, 2),
		tile("goals.year", "goals.year", 2, 2),
		tile("meals.week", "meals.week", 2, 1),
	}
	if _, err := env.DB.BoardPut(ctx, HallBoardKey, items, &store.BoardGrid{Across: 6, Down: 3}, nil); err != nil {
		return fmt.Errorf("seed: hall board arrangement: %w", err)
	}
	return nil
}
