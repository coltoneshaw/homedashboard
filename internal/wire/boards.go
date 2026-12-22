package wire

import (
	"encoding/json"
	"time"
)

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

// MadeBoard is a board a parent made, as the dock and Admin list it.
type MadeBoard struct {
	// Key is the board's address, /boards/{key}. The server picks it from the
	// name when the board is made and it never changes after a rename.
	Key string `json:"key"`
	// Name is what the dock and the page title show.
	Name string `json:"name"`
	// MadeBy is the id of the parent who made it; left out when that person
	// has since left the family or a token made it.
	MadeBy int64 `json:"madeBy,omitempty"`
	// MadeAt is when it was made.
	MadeAt time.Time `json:"madeAt"`
}

// MadeBoardList is the response of GET /api/v1/made-boards: the boards a
// parent made that whoever asked may see, in the order they were made.
type MadeBoardList struct {
	Boards []MadeBoard `json:"boards"`
}

// MadeBoardInput is the body of POST /api/v1/made-boards.
type MadeBoardInput struct {
	// Name is trimmed, and is 1 to 40 characters.
	Name string `json:"name" maxLength:"200"`
	// Everyone shows the new board to the whole family. Left false, it is
	// for the parents alone until a parent says otherwise in Admin.
	Everyone bool `json:"everyone"`
}

// MadeBoardRename is the body of PUT /api/v1/made-boards/{key}.
type MadeBoardRename struct {
	Name string `json:"name" maxLength:"200"`
}
