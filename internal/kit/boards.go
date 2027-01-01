package kit

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// BoardsKit is how a module makes a board of its own and puts it away and
// back: a made board (docs/boards.md) the module holds, which the made-board
// routes neither rename nor remove. Its tiles are not the kit's: a screen
// places them with PUT /boards/{key}, as on any board. Every entry runs in a
// transaction the module holds, in one of the module's own writes by a
// parent, and none publishes: the write's kit.Tells names what a made board
// tells ("dashboard", "visibility", "modules").
type BoardsKit struct{ d home.Deps }

// Boards is the kit's entry for a module's boards.
func Boards(d home.Deps) BoardsKit { return BoardsKit{d: d} }

// boardKey is the start of a made board's key, leaving room for "-999".
var boardKey = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,49}$`)

// BoardThing is a made board's visibility thing.
func BoardThing(key string) string { return "board." + key }

// MakeBoard is a new board a module holds.
type MakeBoard struct {
	// Key is the key it would like, lowercase letters, digits and "-", at
	// most 50 characters; "-2", "-3" ... follow when it is taken.
	Key string
	// Name is its name, cut to 40 characters; " 2", " 3" ... follow when
	// another made board has it.
	Name string
	// Audience is who sees it: Everyone() or ParentsOnly(), the zero value.
	// Unused when Under is set.
	Audience Audience
	// Under is the module's own thing the board sits under ("projects.7"),
	// "" for none. Who sees the board is then who sees that thing, at making
	// and after any change in Visibility, and the board has no rule of its
	// own (UnderChain).
	Under string
}

// MadeBoardPage is the page a made board opens at, as the web routes it
// (web/src/app/App.tsx): the platform's page, not a module's. A test holds
// the two equal. A module never spells it: it asks BoardsKit.Page.
const MadeBoardPage = "/boards/:key"

// madeBoardPrefix is MadeBoardPage up to its key.
var madeBoardPrefix, _, _ = strings.Cut(MadeBoardPage, ":key")

// Page is the page a board's key opens at: MadeBoardPage with the key, for
// a date the module puts on the calendar (home.Event.Page).
func (BoardsKit) Page(key string) string { return madeBoardPrefix + key }

// MadeBoardAt is the key in a path that is a made board's page, false for
// any other path.
func MadeBoardAt(path string) (string, bool) {
	key, ok := strings.CutPrefix(path, madeBoardPrefix)
	return key, ok && key != "" && !strings.Contains(key, "/")
}

// MadeBoardSight is what Sight is asked about a made board: the one place
// its chain is chosen. A made board is at the top of its module and starts
// for the parents alone; one held under a module's thing follows that
// thing's chain, open, and has no rule of its own (UnderChain).
func MadeBoardSight(b *store.MadeBoard) (open bool, chain []string) {
	if b.Under != "" {
		return true, UnderChain(b.Under)
	}
	return false, []string{BoardThing(b.Key)}
}

// SeenMadeBoard reads the made board at key as a sight may see it. made is
// false, with no error, for a key that is no made board; a made board the
// sight may not see is store.ErrNotFound, as if nothing were there.
func SeenMadeBoard(ctx context.Context, db *store.DB, sight Sight, key string) (b store.MadeBoard, made bool, err error) {
	b, err = db.MadeBoardGet(ctx, key)
	if errors.Is(err, store.ErrNotFound) {
		return store.MadeBoard{}, false, nil
	}
	if err != nil {
		return store.MadeBoard{}, false, fmt.Errorf("kit: made board: %w", err)
	}
	if open, chain := MadeBoardSight(&b); !sight.Can(open, chain...) {
		return store.MadeBoard{}, true, store.ErrNotFound
	}
	return b, true, nil
}

// UnderChain is the chain Sight is asked about for a held board or a list
// that sits under a module's thing: the thing, then its module's everything
// ("projects.7", "projects.everything"). It is asked as open, as the module
// shows the thing (Show with open true). The made-board reads and the lists
// kit ask it in place of the board's or the list's own chain, so the three
// cannot drift.
func UnderChain(under string) []string {
	module, _, _ := strings.Cut(under, ".")
	return []string{under, module + ".everything"}
}

// underOwn refuses an Under that is not a thing of module.
func underOwn(what, under, module string) error {
	if under != "" && (module == "" || !strings.HasPrefix(under, module+".") || len(under) == len(module)+1) {
		return fmt.Errorf("kit: %s: under %q is not a thing of %q: %w", what, under, module, ErrNotYours)
	}
	return nil
}

// writeModule is the module whose write the context belongs to.
func writeModule(ctx context.Context) (string, bool) {
	l, ok := ctx.Value(logLinesKey{}).(*logLines)
	if !ok || l.module == "" {
		return "", false
	}
	return l.module, true
}

// actingModule is the module a module entry acts for: a parent's write of
// the module.
func actingModule(ctx context.Context, what string) (string, error) {
	if !auth.From(ctx).Parent() {
		return "", NeedsParent()
	}
	module, ok := writeModule(ctx)
	if !ok {
		return "", fmt.Errorf("kit: %s: outside a write: %w", what, ErrNotYours)
	}
	return module, nil
}

// MakeTx keeps a new empty board the request's module holds, and who sees
// it, inside tx.
func (k BoardsKit) MakeTx(ctx context.Context, tx store.Tx, m *MakeBoard) (store.MadeBoard, error) {
	module, err := actingModule(ctx, "make board")
	if err != nil {
		return store.MadeBoard{}, err
	}
	var by int64
	if who, ok := Actor(ctx); ok {
		by = who
	}
	return makeBoard(ctx, tx, module, by, m)
}

// makeBoard checks and keeps a board module holds, made by by (0 for
// nobody).
func makeBoard(ctx context.Context, tx store.Tx, module string, by int64, m *MakeBoard) (store.MadeBoard, error) {
	if err := underOwn("make board", m.Under, module); err != nil {
		return store.MadeBoard{}, err
	}
	key := m.Key
	if len(key) > 50 {
		key = key[:50]
	}
	if !boardKey.MatchString(key) {
		return store.MadeBoard{}, fmt.Errorf("kit: make board: bad key %q", m.Key)
	}
	name := PlainTextMax(m.Name, 40)
	if name == "" {
		return store.MadeBoard{}, Invalid("The name must be 1 to 40 characters.")
	}
	var everyone bool
	switch m.Audience.audience {
	case "", store.AudienceParents:
	case store.AudienceEveryone:
		everyone = true
	default:
		return store.MadeBoard{}, errors.New("kit: make board: everyone or the parents")
	}
	b, err := store.MadeBoardCreateHeldTx(ctx, tx, &store.HeldBoard{
		Module: module, KeyBase: key, Name: name, MadeBy: by, Thing: BoardThing, Everyone: everyone, Under: m.Under,
	})
	if err != nil {
		return store.MadeBoard{}, fmt.Errorf("kit: make board: %w", err)
	}
	AddFact(ctx, Fact{Label: "board", Value: BoardThing(b.Key)})
	return b, nil
}

// ArchiveTx puts away a board the request's module holds: gone from the
// list of made boards and the dock, still read by its key, arranged by
// nobody. Its tiles and who sees it are kept.
func (k BoardsKit) ArchiveTx(ctx context.Context, tx store.Tx, key string) error {
	module, err := actingModule(ctx, "archive board")
	if err != nil {
		return err
	}
	now := tx.Now()
	if err := store.MadeBoardArchiveTx(ctx, tx, module, key, &now); err != nil {
		return fmt.Errorf("kit: archive board %q: %w", key, err)
	}
	return nil
}

// BringBackTx brings back a board ArchiveTx put away.
func (k BoardsKit) BringBackTx(ctx context.Context, tx store.Tx, key string) error {
	module, err := actingModule(ctx, "bring back board")
	if err != nil {
		return err
	}
	if err := store.MadeBoardArchiveTx(ctx, tx, module, key, nil); err != nil {
		return fmt.Errorf("kit: bring back board %q: %w", key, err)
	}
	return nil
}

// RenameTx renames a board the request's module holds, inside tx: a
// project renamed takes its board's name with it. The name is checked as a
// new board's is (1 to 40 characters, trimmed), and one another board has
// takes the first free number from 2. A board another module holds, or none
// holds, is ErrNotYours.
func (k BoardsKit) RenameTx(ctx context.Context, tx store.Tx, key, name string) (store.MadeBoard, error) {
	module, err := actingModule(ctx, "rename board")
	if err != nil {
		return store.MadeBoard{}, err
	}
	clean := PlainTextMax(name, 40)
	if clean == "" {
		return store.MadeBoard{}, Invalid("The name must be 1 to 40 characters.")
	}
	b, err := store.MadeBoardRenameHeldTx(ctx, tx, module, key, clean)
	if errors.Is(err, store.ErrNotFound) {
		return store.MadeBoard{}, fmt.Errorf("kit: rename board %q: not held by %q: %w", key, module, ErrNotYours)
	}
	if err != nil {
		return store.MadeBoard{}, fmt.Errorf("kit: rename board %q: %w", key, err)
	}
	return b, nil
}

// HeldTilesTx is the tiles of a board the request's module holds, as a
// parent arranged them, put away or not, in their order: none for a board
// nobody has arranged. They are not filtered for any reader: a module reads
// them only to keep them where parents alone read them (a saved template).
// A board another module holds, or none holds, is ErrNotYours.
func (k BoardsKit) HeldTilesTx(ctx context.Context, tx store.Tx, key string) ([]store.BoardItem, error) {
	module, err := actingModule(ctx, "read board tiles")
	if err != nil {
		return nil, err
	}
	b, err := store.MadeBoardGetTx(ctx, tx, key)
	if err != nil {
		return nil, fmt.Errorf("kit: read board %q tiles: %w", key, err)
	}
	if b.Module != module {
		return nil, fmt.Errorf("kit: read board %q tiles: held by %q: %w", key, b.Module, ErrNotYours)
	}
	board, err := store.BoardGetTx(ctx, tx, key)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("kit: read board %q tiles: %w", key, err)
	}
	return board.Items, nil
}
