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
	// Schedule is when the tile shows. Left out, it is always shown.
	Schedule *Schedule `json:"schedule,omitempty"`
	// ShowWhen is the number the tile shows by. Left out, it does not depend
	// on one. A reader is sent it only when they may read that number; a
	// tile whose number they may not read is not sent at all.
	ShowWhen *ShowWhen `json:"showWhen,omitempty"`
	// IsRowStart says this tile begins a row. The tiles before it are packed
	// as before and nothing after it moves up into space left before it. On
	// the first tile it means nothing and is saved as false.
	IsRowStart bool `json:"isRowStart,omitempty"`
	// Shown is whether the showWhen passes now, sent with every showWhen and
	// never asked for: a save ignores it.
	Shown *ShownState `json:"shown,omitempty" readOnly:"true"`
}

// ShownState is a showWhen's answer for now. It carries no number, name or
// status: only whether the tile shows.
type ShownState struct {
	// State is shown or hidden when the number gave a clear answer, and
	// unknown when it did not. Only a clear no is hidden.
	State string `json:"state" enum:"shown,hidden,unknown" tstype:"'shown' | 'hidden' | 'unknown'"`
	// Reason says why it is unknown, to a parent only: the module is off,
	// the number or its person is gone, the number was slow, or it failed.
	Reason string `json:"reason,omitempty" enum:"off,gone,slow,failed" tstype:"'off' | 'gone' | 'slow' | 'failed'"`
}

// ShowWhen says a tile shows only when a number another module offers
// passes a test. Whoever saves it must be able to read the number: every
// refusal about the ask before that is one sentence, the same as a tile
// they cannot add. A board holds at most 16 tiles with one.
type ShowWhen struct {
	// Ask is the number, as GET /outputs/read takes it. byDay is refused.
	Ask OutputAsk `json:"ask"`
	// Test is "over" or "under" valueMilli, "attention" (the number's status
	// asks for attention) or "any" (a value that is not zero).
	Test string `json:"test" enum:"over,under,attention,any" tstype:"'over' | 'under' | 'attention' | 'any'"`
	// ValueMilli is the line for over and under, in thousandths of the
	// output's own unit, as an answer's valueMilli. Required for over and
	// under, refused for the others.
	ValueMilli *int64 `json:"valueMilli,omitempty"`
	// WhileOff is what the tile does while the test does not pass: "closeUp"
	// (the other tiles fill the space) or "replace", as in a Schedule.
	WhileOff string `json:"whileOff" enum:"closeUp,replace" tstype:"'closeUp' | 'replace'"`
	// ReplaceWith is the id of another tile on the same board. Required when
	// WhileOff is "replace", and left out otherwise.
	ReplaceWith string `json:"replaceWith,omitempty" maxLength:"120"`
}

// Schedule says when a tile, or a whole board, shows, in the household's local
// time. A tile or board with none is always shown. A refused schedule is a 400
// with a plain message: not 7 days, a mask past 24 bits, no hours at all, a
// replaceWith that is missing, the tile itself, not on the board or replacing
// the tile that replaces it.
type Schedule struct {
	// Hours is 7 masks, Monday first. Bit 0 of a mask is 00:00 to 01:00, bit
	// 23 is 23:00 to 24:00.
	Hours []int `json:"hours" minItems:"7" maxItems:"7"`
	// WhileOff is "closeUp" (the other tiles fill the space) or "replace".
	// Left out on a board's schedule, which has only hours.
	WhileOff string `json:"whileOff,omitempty" enum:"closeUp,replace" tstype:"'closeUp' | 'replace'"`
	// ReplaceWith is the id of another tile on the same board. Required when
	// WhileOff is "replace", and left out otherwise.
	ReplaceWith string `json:"replaceWith,omitempty" maxLength:"120"`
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
	// Schedule is when the whole board shows (its hours only). Left out, it
	// is always shown.
	Schedule *Schedule `json:"schedule,omitempty"`
	// CanArrange says whether whoever asked may arrange this board: a parent
	// any board, and a person their own page unless a parent has locked it.
	// A screen offers arranging only when it is true.
	CanArrange bool `json:"canArrange"`
	// IsLocked is true on a person's page (me.<id>) a parent has locked, for
	// every reader of it; false on any other board. A parent sets it with
	// boardLocked on the person (PUT /people/{id}).
	IsLocked bool `json:"isLocked"`
	// SavedAt is when the arrangement was last saved, in UTC. Left out for a
	// board nobody has arranged.
	SavedAt string `json:"savedAt,omitempty" format:"date-time"`
}

// BoardInput is the request body for PUT /api/v1/boards/{key}: the whole
// arrangement, in order.
type BoardInput struct {
	Items []BoardItem `json:"items" maxItems:"100"`
	// Grid is the board's grid of squares. Left out, the board has none.
	Grid *BoardGrid `json:"grid,omitempty"`
	// Schedule is when the whole board shows. Left out, it is always shown.
	Schedule *Schedule `json:"schedule,omitempty"`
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
	// Name is trimmed, and is 1 to 40 characters. No other made board has it,
	// whatever the case: a second one is a 409.
	Name string `json:"name" minLength:"1" maxLength:"40"`
	// Everyone shows the new board to the whole family. Left false, it is
	// for the parents alone until a parent says otherwise in Admin.
	Everyone bool `json:"everyone"`
}

// MadeBoardRename is the body of PUT /api/v1/made-boards/{key}. Its name follows
// the same rule as MadeBoardInput.
type MadeBoardRename struct {
	Name string `json:"name" minLength:"1" maxLength:"40"`
}
