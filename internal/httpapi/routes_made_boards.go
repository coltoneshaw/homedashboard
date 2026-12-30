package httpapi

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxBoardName is the longest name a made board may have, in characters. The
// schema holds the same line.
const maxBoardName = 40

// madeBoardsModule is the module id a made board is listed under in Visibility.
const madeBoardsModule = "boards"

// madeBoardThing is the id a made board is kept under in Visibility: the
// board's key, so renaming it keeps its rule.
func madeBoardThing(key string) string { return "board." + key }

// madeBoardSight is what kit.Sees is asked about a made board: the one place
// its chain is chosen. A made board is at the top of its module and starts
// for the parents alone; one held under a module's thing follows that
// thing's chain, open, and has no rule of its own (kit.UnderChain).
func madeBoardSight(b *store.MadeBoard) (open bool, chain []string) {
	if b.Under != "" {
		return true, kit.UnderChain(b.Under)
	}
	return false, []string{madeBoardThing(b.Key)}
}

func (s *Server) registerMadeBoards(api huma.API) {
	huma.Register(api, kit.Op("list-made-boards", http.MethodGet, "/made-boards", "The boards a parent made", "Boards",
		auth.CapWall, kit.Describe("In the order they were made, cut down to the boards whoever asks may see (Admin, "+
			"Visibility). A board someone may not see is left out and its address answers 404.")),
		s.listMadeBoards)
	huma.Register(api, kit.Op("make-board", http.MethodPost, "/made-boards", "Make a board", "Boards",
		auth.CapParent, kit.Status(http.StatusCreated), kit.Describe("The key is picked from the name. A new board is for "+
			"the parents alone unless everyone is true."), kit.Tells("board.made", "dashboard", "visibility", "modules")),
		s.makeBoard)
	huma.Register(api, kit.Op("rename-board", http.MethodPut, "/made-boards/{key}", "Rename a board a parent made", "Boards",
		auth.CapWall, kit.Describe("Parents only. Its key does not change."), kit.Tells("board.renamed", "dashboard", "visibility")),
		s.renameBoard)
	huma.Register(api, kit.Op("remove-board", http.MethodDelete, "/made-boards/{key}", "Remove a board a parent made", "Boards",
		auth.CapWall, kit.Status(http.StatusNoContent), kit.Describe("Parents only. The board, its arrangement, its tiles and "+
			"who sees it go. What the tiles showed is untouched. There is no undo."),
		kit.Tells("board.removed", "dashboard", "visibility", "modules")),
		s.removeBoard)
}

type madeBoardOutput struct {
	Body wire.MadeBoard
}

type madeBoardsOutput struct {
	Body wire.MadeBoardList
}

func toWireMadeBoard(b store.MadeBoard) wire.MadeBoard {
	return wire.MadeBoard{Key: b.Key, Name: b.Name, MadeBy: b.MadeBy, MadeAt: b.MadeAt}
}

// seenMadeBoard reads a made board for whoever asked: store.ErrNotFound when
// there is none, and the same when they may not see it.
func (s *Server) seenMadeBoard(ctx context.Context, key string) error {
	_, err := s.seenMadeBoardRow(ctx, key)
	return err
}

// heldBoard refuses a board a module holds: the module names it, puts it
// away and brings it back, never the made-board routes.
func heldBoard(b *store.MadeBoard) error {
	if b.Module != "" {
		return kit.Refuse("This board belongs to a project.")
	}
	return nil
}

// seenMadeBoardRow is seenMadeBoard with the row it read.
func (s *Server) seenMadeBoardRow(ctx context.Context, key string) (store.MadeBoard, error) {
	b, err := s.db.MadeBoardGet(ctx, key)
	if err != nil {
		return store.MadeBoard{}, err
	}
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return store.MadeBoard{}, err
	}
	if open, chain := madeBoardSight(&b); !sight.Can(open, chain...) {
		return store.MadeBoard{}, store.ErrNotFound
	}
	return b, nil
}

// madeBoardGate refuses a key that is a made board its reader may not see,
// as if nothing were there. Any other key passes.
func (s *Server) madeBoardGate(ctx context.Context, key string) error {
	if _, err := s.db.MadeBoardGet(ctx, key); errors.Is(err, store.ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	return s.seenMadeBoard(ctx, key)
}

func (s *Server) listMadeBoards(ctx context.Context, _ *struct{}) (*madeBoardsOutput, error) {
	all, err := s.db.MadeBoardsList(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	out := wire.MadeBoardList{Boards: []wire.MadeBoard{}}
	for i := range all {
		// A board put away is gone from the list and the dock; its key still reads.
		if all[i].ArchivedAt != nil {
			continue
		}
		if open, chain := madeBoardSight(&all[i]); sight.Can(open, chain...) {
			out.Boards = append(out.Boards, toWireMadeBoard(all[i]))
		}
	}
	return &madeBoardsOutput{Body: out}, nil
}

// cleanBoardName makes a name one plain line and says why it will not do:
// control and format characters (line breaks, NUL, bidi overrides, zero
// width) are dropped before the name is trimmed and its length checked.
func cleanBoardName(name string) (string, error) {
	name = kit.PlainText(name)
	if name == "" {
		return "", kit.Invalid("Give the board a name")
	}
	if utf8.RuneCountInString(name) > maxBoardName {
		return "", kit.Invalid("A board's name can be at most " + strconv.Itoa(maxBoardName) + " characters")
	}
	return name, nil
}

// reservedBoardKeys are the keys a made board must not take: Today, a
// person's page, Admin and every module's id and page.
func (s *Server) reservedBoardKeys() map[string]bool {
	out := map[string]bool{"today": true, "me": true, "admin": true, "boards": true, "design": true}
	all := s.mods.All()
	for i := range all {
		m := &all[i]
		out[m.ID] = true
		for _, p := range m.Pages {
			seg := strings.SplitN(strings.TrimPrefix(p.Path, "/"), "/", 2)[0]
			if seg != "" && !strings.HasPrefix(seg, ":") && !strings.HasPrefix(seg, "*") {
				out[seg] = true
			}
		}
	}
	return out
}

// slugBoardKey is a name as a key: lower case letters and digits with single
// hyphens between.
func slugBoardKey(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	key := b.String()
	if key == "" {
		return "board"
	}
	return key
}

// nameTaken is the sentence for a name another made board has, with the name
// as the parent typed it, cleaned.
func nameTaken(name string) string { return "There is already a board called " + name + "." }

func (s *Server) makeBoard(ctx context.Context, in *struct{ Body wire.MadeBoardInput }) (*madeBoardOutput, error) {
	name, err := cleanBoardName(in.Body.Name)
	if err != nil {
		return nil, err
	}
	reserved := s.reservedBoardKeys()
	base := slugBoardKey(name)
	by := auth.From(ctx).PersonID
	// A taken key gets -2, -3 and so on; a race with another maker comes back
	// as a conflict and tries the next.
	for n := 1; n < 100; n++ {
		key := base
		if n > 1 {
			key = base + "-" + strconv.Itoa(n)
		}
		if reserved[key] {
			continue
		}
		b, err := s.db.MadeBoardCreate(ctx, key, name, by, madeBoardThing(key), in.Body.Everyone)
		if errors.Is(err, store.ErrNameTaken) {
			return nil, kit.Fail(ctx, s.log, kit.When(err, store.ErrNameTaken, nameTaken(name)))
		}
		if errors.Is(err, store.ErrConflict) {
			continue
		}
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		return &madeBoardOutput{Body: toWireMadeBoard(b)}, nil
	}
	return nil, kit.Fail(ctx, s.log, home.Refused{Msg: "Too many boards have a name like that. Pick a different name."})
}

// madeBoardKey names the board in the path.
type madeBoardKey struct {
	Key string `path:"key" pattern:"^[a-z0-9][a-z0-9._-]{0,63}$" doc:"The board's key"`
}

// renameBoardInput names the key itself: huma does not read a path parameter
// from an embedded struct.
type renameBoardInput struct {
	Key  string `path:"key" pattern:"^[a-z0-9][a-z0-9._-]{0,63}$" doc:"The board's key"`
	Body wire.MadeBoardRename
}

func (s *Server) renameBoard(ctx context.Context, in *renameBoardInput) (*madeBoardOutput, error) {
	b, err := s.seenMadeBoardRow(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := cmp.Or(s.mayArrange(ctx, in.Key), heldBoard(&b)); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	name, err := cleanBoardName(in.Body.Name)
	if err != nil {
		return nil, err
	}
	b, err = s.db.MadeBoardRename(ctx, in.Key, name)
	err = kit.When(err, store.ErrNameTaken, nameTaken(name))
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &madeBoardOutput{Body: toWireMadeBoard(b)}, nil
}

func (s *Server) removeBoard(ctx context.Context, in *madeBoardKey) (*struct{}, error) {
	b, err := s.seenMadeBoardRow(ctx, in.Key)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := cmp.Or(s.mayArrange(ctx, in.Key), heldBoard(&b)); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	if err := s.db.MadeBoardDelete(ctx, in.Key, madeBoardThing(in.Key)); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return nil, nil
}

// madeBoardThings lists the made boards for Admin, Visibility, in the order
// they were made. A board under a module's thing is not one: it follows it.
func (s *Server) madeBoardThings(ctx context.Context) ([]home.Thing, error) {
	all, err := s.db.MadeBoardsList(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]home.Thing, 0, len(all))
	for i := range all {
		if all[i].Under != "" {
			continue
		}
		out = append(out, home.Thing{ID: madeBoardThing(all[i].Key), Name: all[i].Name})
	}
	return out, nil
}
