package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxBoardSettings is the most JSON one tile may keep. The schema holds the
// same line; this answers with a sentence instead of a constraint name.
const maxBoardSettings = 2048

// registerBoards wires the arrangement of each dashboard.
func (s *Server) registerBoards(api huma.API) {
	huma.Register(api, kit.Op("get-board", http.MethodGet, "/boards/{key}", "How a dashboard is arranged", "Boards",
		auth.CapWall, kit.Describe("A board nobody has arranged answers with isArranged false and no items. "+
			"canArrange says whether whoever asked may arrange it. Only the tiles whoever asked may see are sent "+
			"(GET /modules lists those widgets); a board with none of them answers as one nobody has arranged.")),
		s.getBoard)
	huma.Register(api, kit.Op("put-board", http.MethodPut, "/boards/{key}", "Arrange a dashboard", "Boards",
		auth.CapWall, kit.Describe("Replaces the whole arrangement, in the order given. A parent arranges any board; "+
			"a person arranges their own page, me.<their id>, unless a parent has locked it; nobody else arranges anything. "+
			"The tiles the writer was not sent stay where they were; a tile they may not see is refused."),
		kit.Tells("board.updated", "dashboard")),
		s.putBoard)
	huma.Register(api, kit.Op("delete-board", http.MethodDelete, "/boards/{key}",
		"Put a dashboard back to how it starts", "Boards", auth.CapWall,
		kit.Describe("The tiles whoever asked was not sent stay, and the board then reads to them as one nobody has arranged."), kit.Status(http.StatusNoContent), kit.Tells("board.updated", "dashboard")),
		s.deleteBoard)
}

type boardKey struct {
	Key string `path:"key" pattern:"^[a-z0-9][a-z0-9._-]{0,63}$" doc:"The board, such as today or me.3"`
}

type boardOutput struct {
	Body wire.Board
}

func toWireBoard(b store.Board, canArrange, locked bool) wire.Board {
	out := wire.Board{
		Key: b.Key, IsArranged: true, CanArrange: canArrange, IsLocked: locked, Items: make([]wire.BoardItem, 0, len(b.Items)),
		SavedAt: b.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if b.Grid != nil {
		out.Grid = &wire.BoardGrid{Across: b.Grid.Across, Down: b.Grid.Down}
	}
	out.Schedule = toWireSchedule(b.Schedule)
	for _, it := range b.Items {
		out.Items = append(out.Items, wire.BoardItem{
			ID:         it.ID,
			Widget:     it.Widget,
			Size:       fmt.Sprintf("%dx%d", it.Cols, it.Rows),
			Settings:   it.Settings,
			Schedule:   toWireSchedule(it.Schedule),
			ShowWhen:   toWireShowWhen(it.ShowWhen),
			IsRowStart: it.StartsRow,
		})
	}
	return out
}

func toWireSchedule(s *store.Schedule) *wire.Schedule {
	if s == nil {
		return nil
	}
	return &wire.Schedule{Hours: s.Hours, WhileOff: s.WhileOff, ReplaceWith: s.ReplaceWith}
}

func fromWireSchedule(s *wire.Schedule) *store.Schedule {
	if s == nil {
		return nil
	}
	return &store.Schedule{Hours: s.Hours, WhileOff: s.WhileOff, ReplaceWith: s.ReplaceWith}
}

func (s *Server) getBoard(ctx context.Context, in *boardKey) (*boardOutput, error) {
	sight, err := s.boardGate(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	can, err := s.canArrange(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	gone, err := s.personGone(ctx, sight, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if gone {
		// Not locked either: a missing person's page is not.
		return &boardOutput{Body: unarranged(in.Key, can, false)}, nil
	}
	locked, err := s.pageLocked(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	b, err := s.db.BoardGet(ctx, in.Key)
	if errors.Is(err, store.ErrNotFound) {
		return &boardOutput{Body: unarranged(in.Key, can, locked)}, nil
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	sees, switches, err := s.seesWidgets(ctx, sight)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	reads, err := s.showReadsFor(ctx, sight, switches, b.Items)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	body, err := s.sentBoard(ctx, sight, reads.hides(sees), b, can, locked)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &boardOutput{Body: body}, nil
}

// badSchedule is a refused schedule as its plain sentence.
func badSchedule(err error) error {
	return huma.Error400BadRequest(strings.TrimPrefix(err.Error(), store.ErrBadSchedule.Error()+": "))
}

// boardGate is what every board route asks first, and the reader's sight.
// A board whose reader may not see it at all is store.ErrNotFound, the same
// as a key nothing answers: a made board they may not see, and the board
// behind a module's page they may not open (modules.Registry.SeesBoard).
func (s *Server) boardGate(ctx context.Context, key string) (kit.Sight, error) {
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return kit.Sight{}, err
	}
	// The board and each of its tiles are asked about by their pages' chains.
	if err := sight.Prepare(s.mods.SightChains()...); err != nil {
		return kit.Sight{}, err
	}
	var child int64
	if sight.Child() {
		child = auth.From(ctx).PersonID
	}
	if _, _, err := s.mods.OpensBoard(ctx, sight, child, key); err != nil {
		return kit.Sight{}, err
	}
	return sight, nil
}

// personGone says whether key is the page of a person who is not here, as
// a reader who is not a parent is told: someone set inactive reads the same
// as someone who never was, a page nobody arranged. A parent reads it as it
// is.
func (s *Server) personGone(ctx context.Context, sight kit.Sight, key string) (bool, error) {
	owner := boardOwner(key)
	if owner == 0 || sight.Parent() {
		return false, nil
	}
	_, err := kit.ActivePerson(ctx, s.db, owner)
	if errors.Is(err, store.ErrNotFound) {
		return true, nil
	}
	return false, err
}

// unarranged is the answer for a board with no arrangement for its reader.
func unarranged(key string, canArrange, locked bool) wire.Board {
	return wire.Board{Key: key, Items: []wire.BoardItem{}, CanArrange: canArrange, IsLocked: locked}
}

// boardFor is a stored board as its reader is sent it: only the tiles hides
// lets through, and no arrangement at all when it lets none through.
func (s *Server) boardFor(hides func(store.BoardItem) bool, b store.Board, canArrange, locked bool) wire.Board {
	view, arranged := boardView(b, hides)
	if !arranged {
		return unarranged(b.Key, canArrange, locked)
	}
	return toWireBoard(view, canArrange, locked)
}

// sentBoard is boardFor with each sent showWhen's answer for now.
func (s *Server) sentBoard(ctx context.Context, sight kit.Sight, hides func(store.BoardItem) bool, b store.Board, canArrange, locked bool) (wire.Board, error) {
	out := s.boardFor(hides, b, canArrange, locked)
	if err := s.shownFor(ctx, sight, out.Items, b.Items); err != nil {
		return wire.Board{}, err
	}
	return out, nil
}

// putBoardInput names the key itself: huma does not read a path parameter
// from an embedded struct.
type putBoardInput struct {
	Key  string `path:"key" pattern:"^[a-z0-9][a-z0-9._-]{0,63}$" doc:"The board, such as today or me.3"`
	Body wire.BoardInput
}

func (s *Server) putBoard(ctx context.Context, in *putBoardInput) (*boardOutput, error) {
	sight, err := s.boardGate(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := s.mayArrange(ctx, in.Key); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	items := make([]store.BoardItem, 0, len(in.Body.Items))
	seen := make(map[string]bool, len(in.Body.Items))
	byDay := map[string]bool{}
	for _, it := range in.Body.Items {
		if seen[it.ID] {
			return nil, kit.Fail(ctx, s.log, kit.Invalid("the tile "+it.ID+" is on the board twice"))
		}
		seen[it.ID] = true
		if len(it.Settings) > maxBoardSettings {
			return nil, kit.Fail(ctx, s.log, kit.Invalid("the settings of "+it.ID+" are too long"))
		}
		// A tile with nothing to keep is stored as none, whether the field
		// was left out or sent as null.
		var settings []byte
		if len(it.Settings) > 0 && string(it.Settings) != "null" {
			settings = it.Settings
		}
		if it.ShowWhen != nil && it.ShowWhen.Ask.ByDay {
			byDay[it.ID] = true
		}
		// The pattern on Size has already held: one digit, an x, one digit.
		items = append(items, store.BoardItem{
			ID:        it.ID,
			Widget:    it.Widget,
			Cols:      int(it.Size[0] - '0'),
			Rows:      int(it.Size[2] - '0'),
			Settings:  settings,
			Schedule:  fromWireSchedule(it.Schedule),
			ShowWhen:  fromWireShowWhen(it.ShowWhen),
			StartsRow: it.IsRowStart,
		})
	}
	if err := showWhenCaps(items); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	var grid *store.BoardGrid
	if g := in.Body.Grid; g != nil {
		grid = &store.BoardGrid{Across: g.Across, Down: g.Down}
	}
	sees, switches, err := s.seesWidgets(ctx, sight)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// The board as it was, for the numbers its hidden tiles read and the
	// showWhens a parent sends back unchanged. A tile saved after this read
	// has a number nobody asked about, so this write keeps it unseen.
	before, err := s.storedBoard(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	var storedItems []store.BoardItem
	if before != nil {
		storedItems = before.Items
	}
	reads, err := s.showReadsFor(ctx, sight, switches, items, storedItems)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if !sight.Parent() {
		// A parent may keep a tile of any widget, even one no module has any
		// more; anyone else only one they may see, naming a thing they may
		// see. A thing hidden from them and one that is gone answer alike.
		for _, it := range items {
			if !sees(it.Widget) || reads.thingHides(it) {
				return nil, kit.Fail(ctx, s.log, kit.Invalid(notHere))
			}
		}
	}
	if err := s.checkShowWhen(ctx, reads, before, items, byDay); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	hides := reads.hides(sees)
	if !sight.Parent() {
		// What they sent is checked as if it were the whole board, so a
		// schedule naming a tile they were not sent is refused as one naming
		// a tile that is not there.
		if err := store.ValidateSchedules(fromWireSchedule(in.Body.Schedule), items); err != nil {
			return nil, kit.Fail(ctx, s.log, badSchedule(err))
		}
	}
	b, _, err := s.db.BoardChange(ctx, in.Key, func(stored *store.Board) (*store.Board, error) {
		if err := s.tileNames(stored, items); err != nil {
			return nil, err
		}
		// What the writer was not sent, they cannot have meant to take off.
		return &store.Board{Items: mergeHidden(stored, items, hides), Grid: grid, Schedule: fromWireSchedule(in.Body.Schedule)}, nil
	})
	if errors.Is(err, store.ErrBadSchedule) {
		return nil, kit.Fail(ctx, s.log, badSchedule(err))
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	locked, err := s.pageLocked(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	body, err := s.sentBoard(ctx, sight, hides, b, true, locked)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &boardOutput{Body: body}, nil
}

// tileNames refuses a tile the screen could not draw: one of a widget that
// goes on a board once, under an id that is not the widget's. A tile already
// stored under that id is let through, so no board saved before the rule is
// refused on its next save.
func (s *Server) tileNames(stored *store.Board, items []store.BoardItem) error {
	kept := map[[2]string]bool{}
	if stored != nil {
		for _, it := range stored.Items {
			kept[[2]string{it.ID, it.Widget}] = true
		}
	}
	for _, it := range items {
		if it.ID != it.Widget && s.mods.PlacedOnce(it.Widget) && !kept[[2]string{it.ID, it.Widget}] {
			return kit.Invalid("the tile " + it.ID + " must be named " + it.Widget)
		}
	}
	return nil
}

func (s *Server) deleteBoard(ctx context.Context, in *boardKey) (*struct{}, error) {
	sight, err := s.boardGate(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := s.mayArrange(ctx, in.Key); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	sees, switches, err := s.seesWidgets(ctx, sight)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	before, err := s.storedBoard(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	var reads showReads
	if before != nil {
		if reads, err = s.showReadsFor(ctx, sight, switches, before.Items); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
	}
	hides := reads.hides(sees)
	_, _, err = s.db.BoardChange(ctx, in.Key, func(stored *store.Board) (*store.Board, error) {
		if stored == nil {
			return nil, store.ErrNotFound
		}
		// The tiles a person was not sent stay; the rest of the board is put
		// back, and reads to them as its starting layout.
		return keptForDelete(*stored, hides, sight.Parent())
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

// storedBoard is the board under key as it is kept, or nil when nobody
// arranged it.
func (s *Server) storedBoard(ctx context.Context, key string) (*store.Board, error) {
	b, err := s.db.BoardGet(ctx, key)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// personBoard is the key of the one board that is a person's own: their
// page, "me.<their id>". Every other board is the whole family's.
const personBoard = "me."

// boardOwner is whose board key names: the person's id for "me.<id>", and 0
// for a board that is the whole family's.
func boardOwner(key string) int64 {
	rest, ok := strings.CutPrefix(key, personBoard)
	if !ok {
		return 0
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

// pageLocked is whether key is a person's page that a parent has locked
// (people.board_locked). False for every other board and for a person who is
// gone. Every reader of the board is told, so a screen can say why Arrange is
// missing.
func (s *Server) pageLocked(ctx context.Context, key string) (bool, error) {
	owner := boardOwner(key)
	if owner == 0 {
		return false, nil
	}
	person, err := s.db.PersonGet(ctx, owner)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return person.BoardLocked, nil
}

// canArrange is the one rule for who arranges a board. A parent arranges any
// of them but a made board put away, which nobody arranges, and a board a
// parent made is arranged by parents alone. A person arranges their own page, signed in as themselves, unless
// a parent has locked it (people.board_locked). Nobody else arranges
// anything: not a brother or sister, not a screen nobody is signed in at,
// not a token without the admin scope. This is not kid lock, which is about
// the screen and is asked before any handler runs.
func (s *Server) canArrange(ctx context.Context, key string) (bool, error) {
	who := auth.From(ctx)
	made, err := s.db.MadeBoardGet(ctx, key)
	switch {
	case err == nil && made.ArchivedAt != nil:
		// A board put away is arranged by nobody, a parent included.
		return false, nil
	case err == nil:
		// A board a parent made is arranged by parents alone, however many may see it.
		return who.Parent(), nil
	case !errors.Is(err, store.ErrNotFound):
		return false, err
	}
	if who.Parent() {
		return true, nil
	}
	owner := boardOwner(key)
	if !who.Is(owner) {
		return false, nil
	}
	person, err := s.db.PersonGet(ctx, owner)
	if errors.Is(err, store.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return person.Active && !person.BoardLocked, nil
}

// mayArrange is canArrange for a write: nil, or kit.NeedsParent(), because a
// parent arranges any board. Fail sends the type only to a reader a parent
// could step in for.
func (s *Server) mayArrange(ctx context.Context, key string) error {
	can, err := s.canArrange(ctx, key)
	if err != nil {
		return err
	}
	if can {
		return nil
	}
	if made, err := s.db.MadeBoardGet(ctx, key); err == nil && made.ArchivedAt != nil {
		return kit.Refuse("This board is put away.")
	}
	return kit.NeedsParent()
}
