package wire

import "encoding/json"

// BoardItem is one tile on a board: which widget draws it, its shape, and
// whatever that widget keeps for it.
type BoardItem struct {
	// ID names the tile on its board: the widget's id, or the id of the one
	// thing it shows, such as "goals.goal:g-camp".
	ID string `json:"id" minLength:"1" maxLength:"120"`
	// Widget is the id of the widget that draws it, as "module.name".
	Widget string `json:"widget" pattern:"^[a-z][a-z0-9]{0,29}\\.[a-z][a-zA-Z0-9]{0,39}$"`
	// Size is the tile's shape in cells, across by down: "2x1".
	Size string `json:"size" pattern:"^[12346]x[123]$"`
	// Settings is the widget's own JSON for this tile. The server keeps it
	// as given; the widget reads it back through its own parser.
	Settings json.RawMessage `json:"settings,omitempty"`
}

// BoardGrid is a board's grid of square cells: how many go across the screen
// and how many down. The screen sizes the squares so that many fit.
type BoardGrid struct {
	Across int `json:"across" minimum:"4" maximum:"8"`
	Down   int `json:"down" minimum:"2" maximum:"4"`
}

// Board is one dashboard as the family arranged it.
type Board struct {
	Key string `json:"key"`
	// IsArranged is false for a board nobody has arranged: Items is then
	// empty and the screen shows its own starting layout.
	IsArranged bool        `json:"isArranged"`
	Items      []BoardItem `json:"items"`
	// Grid is left out for a board with no grid of its own: its rows share
	// the height of the screen.
	Grid *BoardGrid `json:"grid,omitempty"`
	// CanArrange says whether whoever asked may arrange this board: a parent
	// any board, and a person their own page unless a parent has locked it.
	// A screen offers arranging only when it is true.
	CanArrange bool `json:"canArrange"`
}

// BoardInput is the request body for PUT /api/v1/boards/{key}: the whole
// arrangement, in order.
type BoardInput struct {
	Items []BoardItem `json:"items" maxItems:"100"`
	// Grid is the board's grid of squares. Left out, the board has none.
	Grid *BoardGrid `json:"grid,omitempty"`
}
