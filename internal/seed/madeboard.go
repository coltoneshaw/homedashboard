package seed

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// KitchenBoardKey is the key of the made board the seed leaves, as the
// product keys a board named "Kitchen".
const KitchenBoardKey = "kitchen"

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
	return nil
}
