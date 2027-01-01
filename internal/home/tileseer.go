package home

import (
	"context"
	"encoding/json"
	"slices"
)

// Tile is one tile as its module is asked about it: its widget and the
// widget's own settings JSON, or nil.
type Tile struct {
	Widget   string
	Settings []byte
}

// TileSeer is a module whose widgets name one of its own things in a
// tile's settings: a goal by its series, a list by its id, a person's
// training by the person. The board sends a reader a tile only when they
// may see the thing it names, so a tile never tells a reader of a thing
// its module would not show them (docs/visibility.md, "Tiles").
type TileSeer interface {
	// NamingWidgets is the module's widgets whose settings name a thing.
	NamingWidgets() []string
	// HiddenTiles says, for each tile and in their order, whether the
	// reader in ctx may not be sent it: the thing it names is hidden from
	// them or is gone, and the two answer alike. A tile that names nothing
	// yet is not hidden. It reads each kind of thing once, however many
	// tiles there are.
	HiddenTiles(ctx context.Context, tiles []Tile) ([]bool, error)
}

// TileIDs is the id each tile's settings give under key, in the tiles'
// order: 0 for a tile whose settings name none, as its widget reads them (a
// whole number above zero, or nothing).
func TileIDs(tiles []Tile, key string) []int64 {
	out := make([]int64, len(tiles))
	for i, t := range tiles {
		var raw map[string]json.RawMessage
		if len(t.Settings) == 0 || json.Unmarshal(t.Settings, &raw) != nil {
			continue
		}
		var id int64
		if json.Unmarshal(raw[key], &id) == nil && id > 0 {
			out[i] = id
		}
	}
	return out
}

// HiddenByID is which of tiles name an id seen leaves out: a tile whose id
// is 0 names nothing yet and is not hidden. seen is asked once, with each id
// the tiles name.
func HiddenByID(ctx context.Context, tiles []Tile, key string, seen func(context.Context, []int64) ([]int64, error)) ([]bool, error) {
	ids := TileIDs(tiles, key)
	var asked []int64
	for _, id := range ids {
		if id != 0 && !slices.Contains(asked, id) {
			asked = append(asked, id)
		}
	}
	out := make([]bool, len(tiles))
	if len(asked) == 0 {
		return out, nil
	}
	got, err := seen(ctx, asked)
	if err != nil {
		return nil, err
	}
	for i, id := range ids {
		out[i] = id != 0 && !slices.Contains(got, id)
	}
	return out, nil
}
